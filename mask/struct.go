// Copyright (c) 2026 WhatLabs

package mask

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	redactorType    = reflect.TypeFor[Redactor]()
	defaultTagNames = []string{DefaultTagName}
)

// Masker sanitizes structs, maps, slices, and strings according to configured
// struct tags, map key rules, placeholder, optional AES-GCM encryption key,
// hash salt, and custom rules.
//
// The zero value of Masker is ready to use and behaves identically to the
// package defaults (`mask` tag, "***" placeholder, max depth 32). A Masker is
// safe for concurrent use by multiple goroutines.
type Masker struct {
	placeholder string
	key         string
	hashSalt    string
	tagNames    []string
	maxDepth    int
	customRules map[string]RuleFunc
	paramRules  map[string]ParamRuleFunc
	keyRules    map[string]string // lowercased map key -> rule spec

	cacheMu            sync.Mutex
	cachedVer          atomic.Uint64
	structMetaCache    sync.Map // map[reflect.Type]*structMeta
	typeSensitiveCache sync.Map // map[reflect.Type]bool
}

// Option configures a [Masker] created with [New] or [Masker.Clone].
type Option func(*Masker) error

// WithPlaceholder overrides the replacement string used for full redaction
// (default [DefaultPlaceholder]).
func WithPlaceholder(placeholder string) Option {
	return func(m *Masker) error {
		if placeholder == "" {
			return fmt.Errorf("%w: placeholder must not be empty", ErrInvalidOption)
		}
		m.placeholder = placeholder
		return nil
	}
}

// WithKey configures a 16-, 24-, or 32-byte AES-GCM encryption key for
// [RuleFull] fields. Ciphertexts can be recovered via [Decrypt].
func WithKey(key string) Option {
	return func(m *Masker) error {
		if key == "" {
			m.key = ""
			return nil
		}
		if err := validateKey(key); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidOption, err)
		}
		m.key = key
		return nil
	}
}

// WithHashSalt configures a salt so [RuleHash] fields compute salted
// HMAC-SHA256 ([HMAC]) instead of plain SHA-256 ([Hash]).
func WithHashSalt(salt string) Option {
	return func(m *Masker) error {
		m.hashSalt = salt
		return nil
	}
}

// WithTagNames configures the ordered list of struct tag keys inspected on each
// field (default: `mask`). Earlier tags take precedence when multiple tags are
// present on the same field. For the `"log"` tag, only `"omit"`, `"mask"`, and
// `"mask:<rule>"` values are interpreted so unrelated log metadata tags are ignored.
func WithTagNames(tags ...string) Option {
	return func(m *Masker) error {
		if len(tags) == 0 {
			return fmt.Errorf("%w: at least one tag name is required", ErrInvalidOption)
		}
		out := make([]string, 0, len(tags))
		for _, t := range tags {
			t = strings.TrimSpace(t)
			if t == "" {
				return fmt.Errorf("%w: tag name must not be empty", ErrInvalidOption)
			}
			out = append(out, t)
		}
		m.tagNames = out
		return nil
	}
}

// WithCustomRule registers a custom masking rule available by name on this
// [Masker] (usable in struct tags, map key rules, and [Masker.Apply]).
// Structural directives ("omit", "full", "mask", "true") are reserved and
// cannot be overridden.
func WithCustomRule(name string, fn RuleFunc) Option {
	return func(m *Masker) error {
		name = strings.TrimSpace(name)
		if name == "" || isReservedRuleName(name) {
			return fmt.Errorf("%w: custom rule name %q is empty or reserved", ErrInvalidOption, name)
		}
		if fn == nil {
			return fmt.Errorf("%w: custom rule %q function must not be nil", ErrInvalidOption, name)
		}
		if m.customRules == nil {
			m.customRules = make(map[string]RuleFunc)
		}
		m.customRules[name] = fn
		return nil
	}
}

// WithParamRule registers a parameterized custom rule on this [Masker]
// (e.g., registering "pii" enables tags like `mask:"pii:strict"` and
// `log:"mask:pii:strict"`). Names must not be reserved or contain ':'.
func WithParamRule(name string, fn ParamRuleFunc) Option {
	return func(m *Masker) error {
		name = strings.TrimSpace(name)
		if name == "" || isReservedRuleName(name) || strings.ContainsRune(name, ':') {
			return fmt.Errorf("%w: param rule name %q is empty, reserved, or contains ':'", ErrInvalidOption, name)
		}
		if fn == nil {
			return fmt.Errorf("%w: param rule %q function must not be nil", ErrInvalidOption, name)
		}
		if m.paramRules == nil {
			m.paramRules = make(map[string]ParamRuleFunc)
		}
		m.paramRules[name] = fn
		return nil
	}
}

// WithKeyRules configures case-insensitive key-based masking for Go maps
// (such as HTTP headers or dynamic JSON payloads), mapping key names to any
// built-in or custom rule (e.g., `map[string]string{"password": mask.RuleOmit,
// "authorization": mask.RuleToken, "phone": mask.RulePhone}`).
func WithKeyRules(rules map[string]string) Option {
	return func(m *Masker) error {
		if len(rules) == 0 {
			m.keyRules = nil
			return nil
		}
		out := make(map[string]string, len(rules))
		for k, r := range rules {
			key := strings.ToLower(strings.TrimSpace(k))
			rule := strings.TrimSpace(r)
			if key == "" || rule == "" {
				return fmt.Errorf("%w: key rule key and rule must not be empty", ErrInvalidOption)
			}
			out[key] = rule
		}
		m.keyRules = out
		return nil
	}
}

// WithMaxDepth overrides the maximum recursion depth when sanitizing nested
// values (default [DefaultMaxDepth]).
func WithMaxDepth(depth int) Option {
	return func(m *Masker) error {
		if depth <= 0 {
			return fmt.Errorf("%w: max depth must be positive, got %d", ErrInvalidOption, depth)
		}
		m.maxDepth = depth
		return nil
	}
}

// New constructs a configured [Masker].
func New(opts ...Option) (*Masker, error) {
	m := &Masker{
		placeholder: DefaultPlaceholder,
		tagNames:    []string{DefaultTagName},
		maxDepth:    DefaultMaxDepth,
	}
	if err := applyOptions(m, opts); err != nil {
		return nil, err
	}
	return m, nil
}

// Clone returns a copy of m with opts applied, without mutating m.
func (m *Masker) Clone(opts ...Option) (*Masker, error) {
	cp := &Masker{
		placeholder: m.getPlaceholder(),
		key:         m.key,
		hashSalt:    m.hashSalt,
		tagNames:    slices.Clone(m.getTagNames()),
		maxDepth:    m.getMaxDepth(),
		customRules: maps.Clone(m.customRules),
		paramRules:  maps.Clone(m.paramRules),
		keyRules:    maps.Clone(m.keyRules),
	}
	if err := applyOptions(cp, opts); err != nil {
		return nil, err
	}
	return cp, nil
}

func applyOptions(m *Masker, opts []Option) error {
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(m); err != nil {
			return err
		}
	}
	return nil
}

func (m *Masker) getPlaceholder() string {
	if m.placeholder == "" {
		return DefaultPlaceholder
	}
	return m.placeholder
}

func (m *Masker) getTagNames() []string {
	if len(m.tagNames) == 0 {
		return defaultTagNames
	}
	return m.tagNames
}

func (m *Masker) getMaxDepth() int {
	if m.maxDepth <= 0 {
		return DefaultMaxDepth
	}
	return m.maxDepth
}

var defaultMasker = &Masker{
	placeholder: DefaultPlaceholder,
	tagNames:    defaultTagNames,
	maxDepth:    DefaultMaxDepth,
}

// Sanitize recursively sanitizes value using the default [Masker] (`mask` tag),
// converting structs with sensitive fields into map[string]any with `omit` and
// `json:"-"` fields excluded and embedded anonymous structs flattened like
// encoding/json. Types without sensitive tags (such as [time.Time]) are
// returned untouched.
func Sanitize(value any) any {
	return defaultMasker.Sanitize(value)
}

// Struct returns a sanitized copy of v preserving its concrete Go type T using
// the default [Masker] (`mask` tag). The original value is never mutated.
// Fields tagged `omit` are set to their zero value.
//
// Because Go's reflect package cannot replace unexported struct fields without
// unsafe memory access, unexported anonymous embedded pointers (e.g., `*secret`)
// cannot be cloned safely; embed by value, export the embedded pointer type, or
// use [Sanitize] instead.
func Struct[T any](v T) T {
	return StructWith(defaultMasker, v)
}

// StructWith returns a sanitized copy of v preserving its concrete Go type T
// using m. The original value is never mutated. See [Struct] for unexported
// embedded pointer caveats.
func StructWith[T any](m *Masker, v T) T {
	if m == nil {
		m = defaultMasker
	}
	rv := reflect.ValueOf(&v).Elem()
	if (rv.Kind() == reflect.Interface && rv.IsNil()) || !m.HasSensitiveFields(rv.Type()) {
		return v
	}
	out := m.cloneValue(rv, 0, nil)
	return out.Interface().(T)
}

// Apply masks value according to rule using m's placeholder, encryption key,
// hash salt, and custom or globally registered rules.
func (m *Masker) Apply(value, rule string) string {
	r := m.parseRuleSpec(rule, false)
	if r.action == actionOmit {
		return ""
	}
	return m.applyParsedRule(value, r)
}

func (m *Masker) syncGlobalVersion() {
	ver := globalRulesVer.Load()
	if m.cachedVer.Load() == ver {
		return
	}
	m.cacheMu.Lock()
	if m.cachedVer.Load() != ver {
		m.structMetaCache.Clear()
		m.typeSensitiveCache.Clear()
		m.cachedVer.Store(ver)
	}
	m.cacheMu.Unlock()
}

// HasSensitiveFields reports whether values of type t (or any nested field,
// element, or interface inside t) may require masking under m's tag, key, or
// [Redactor] rules. Results are cached per reflect.Type.
func (m *Masker) HasSensitiveFields(t reflect.Type) bool {
	if t == nil {
		return false
	}
	m.syncGlobalVersion()
	if cached, ok := m.typeSensitiveCache.Load(t); ok {
		return cached.(bool)
	}
	res := m.computeTypeSensitive(t, make(map[reflect.Type]bool))
	m.typeSensitiveCache.Store(t, res)
	return res
}

// Sanitize recursively sanitizes value into JSON-safe structures, converting
// structs containing sensitive tags into map[string]any with `omit` and `json:"-"`
// fields excluded (flattening embedded anonymous structs like encoding/json),
// applying [Redactor] implementations, and applying [WithKeyRules] to maps.
// Plain structs without sensitive tags (such as [time.Time]) pass through untouched.
func (m *Masker) Sanitize(value any) any {
	if value == nil {
		return nil
	}
	t := reflect.TypeOf(value)
	if !m.HasSensitiveFields(t) {
		return value
	}
	return m.sanitizeValue(reflect.ValueOf(value), 0, nil)
}

func (m *Masker) parseFieldRule(field reflect.StructField) parsedRule {
	for _, tagName := range m.getTagNames() {
		raw := strings.TrimSpace(field.Tag.Get(tagName))
		if raw == "" {
			continue
		}
		if r := m.parseRuleSpec(raw, tagName == "log"); r.action != actionNone {
			return r
		}
	}
	return parsedRule{action: actionNone}
}

func (m *Masker) parseRuleSpec(raw string, isLogTag bool) parsedRule {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return parsedRule{action: actionNone}
	}

	if isLogTag {
		switch {
		case raw == RuleOmit:
			return parsedRule{action: actionOmit}
		case raw == "mask":
			return parsedRule{action: actionFull}
		case strings.HasPrefix(raw, "mask:"):
			raw = strings.TrimPrefix(raw, "mask:")
		default:
			return parsedRule{action: actionNone}
		}
	} else {
		raw = strings.TrimPrefix(raw, "mask:")
	}

	return m.resolveRuleName(raw)
}

func (m *Masker) resolveRuleName(raw string) parsedRule {
	if m.customRules != nil {
		if fn, ok := m.customRules[raw]; ok {
			return parsedRule{action: actionCustom, customFn: fn}
		}
	}
	if fn, ok := lookupGlobalRule(raw); ok {
		return parsedRule{action: actionCustom, customFn: fn}
	}
	if r, ok := builtinRules[raw]; ok {
		return r
	}
	if name, param, ok := strings.Cut(raw, ":"); ok {
		if r, matched := m.resolveParamRule(name, param); matched {
			return r
		}
	}
	// Fail closed on unrecognized rule specs so typos never leak plaintext.
	return parsedRule{action: actionFull}
}

func (m *Masker) resolveParamRule(name, param string) (parsedRule, bool) {
	if m.paramRules != nil {
		if fn, ok := m.paramRules[name]; ok {
			return parsedRule{action: actionParam, param: param, paramFn: fn}, true
		}
	}
	if fn, ok := lookupGlobalParamRule(name); ok {
		return parsedRule{action: actionParam, param: param, paramFn: fn}, true
	}
	if name == "keep" {
		return parseKeepSpec(param)
	}
	return parsedRule{}, false
}

func parseKeepSpec(spec string) (parsedRule, bool) {
	headStr, tailStr, ok := strings.Cut(spec, ",")
	if !ok {
		return parsedRule{}, false
	}
	head, err1 := strconv.Atoi(strings.TrimSpace(headStr))
	tail, err2 := strconv.Atoi(strings.TrimSpace(tailStr))
	if err1 != nil || err2 != nil || head < 0 || tail < 0 || (head == 0 && tail == 0) {
		return parsedRule{}, false
	}
	return parsedRule{
		action:     actionKeep,
		keepPrefix: head,
		keepSuffix: tail,
	}, true
}

func (m *Masker) applyParsedRule(s string, rule parsedRule) string {
	if int(rule.action) < len(simpleRuleFuncs) {
		if fn := simpleRuleFuncs[rule.action]; fn != nil {
			return fn(s)
		}
	}
	switch rule.action {
	case actionHash:
		if m.hashSalt != "" {
			return HMAC(s, m.hashSalt)
		}
		return Hash(s)
	case actionKeep:
		return Keep(s, rule.keepPrefix, rule.keepSuffix)
	case actionCustom:
		return rule.customFn(s)
	case actionParam:
		return rule.paramFn(s, rule.param)
	default:
		return m.redactFull(s)
	}
}

func (m *Masker) redactFull(value any) string {
	if m.key == "" {
		return m.getPlaceholder()
	}
	// WithKey validates m.key at construction time.
	enc, _ := encryptBytes(fmt.Append(nil, value), m.key)
	return enc
}

func (m *Masker) lookupKeyRule(key string) (parsedRule, bool) {
	if len(m.keyRules) == 0 {
		return parsedRule{}, false
	}
	raw, ok := m.keyRules[strings.ToLower(key)]
	if !ok {
		return parsedRule{}, false
	}
	return m.parseRuleSpec(raw, false), true
}

func implementsRedactor(t reflect.Type) bool {
	return t.Implements(redactorType) || (t.Kind() != reflect.Pointer && reflect.PointerTo(t).Implements(redactorType))
}

func (m *Masker) computeTypeSensitive(t reflect.Type, visiting map[reflect.Type]bool) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if implementsRedactor(t) {
		return true
	}

	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.Slice, reflect.Array:
		return m.computeTypeSensitive(t.Elem(), visiting)
	case reflect.Map:
		return len(m.keyRules) > 0 || m.computeTypeSensitive(t.Elem(), visiting)
	case reflect.Struct:
		return m.computeStructSensitive(t, visiting)
	default:
		return false
	}
}

func (m *Masker) computeStructSensitive(t reflect.Type, visiting map[reflect.Type]bool) bool {
	if visiting[t] {
		return false
	}
	visiting[t] = true
	for f := range t.Fields() {
		if !f.IsExported() && (!f.Anonymous || !isFlattenableStructType(f.Type)) {
			continue
		}
		if m.parseFieldRule(f).action != actionNone || m.computeTypeSensitive(f.Type, visiting) {
			return true
		}
	}
	return false
}

type structFieldMeta struct {
	name            string
	rule            parsedRule
	exported        bool
	jsonSkip        bool
	anonymous       bool
	nestedSensitive bool
}

type structMeta struct {
	fields       []structFieldMeta
	hasAnonymous bool
}

func isFlattenableStructType(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || implementsRedactor(t) {
		return false
	}
	for f := range t.Fields() {
		if f.IsExported() {
			return true
		}
	}
	return false
}

func (m *Masker) getStructMeta(t reflect.Type) *structMeta {
	m.syncGlobalVersion()
	if cached, ok := m.structMetaCache.Load(t); ok {
		return cached.(*structMeta)
	}

	numField := t.NumField()
	meta := &structMeta{fields: make([]structFieldMeta, numField)}
	for i := range numField {
		field := t.Field(i)
		fm := &meta.fields[i]
		fm.exported = field.IsExported()
		if !fm.exported {
			if field.Anonymous && isFlattenableStructType(field.Type) {
				_, jsonSkip, hasExplicitJSON := resolveFieldName(field)
				if !hasExplicitJSON && !jsonSkip {
					fm.anonymous = true
					fm.nestedSensitive = m.HasSensitiveFields(field.Type)
					meta.hasAnonymous = true
				}
			}
			continue
		}
		var hasExplicitJSON bool
		fm.name, fm.jsonSkip, hasExplicitJSON = resolveFieldName(field)
		fm.rule = m.parseFieldRule(field)
		if fm.rule.action == actionNone {
			fm.nestedSensitive = m.HasSensitiveFields(field.Type)
			if field.Anonymous && !hasExplicitJSON && !fm.jsonSkip && isFlattenableStructType(field.Type) {
				fm.anonymous = true
				meta.hasAnonymous = true
			}
		}
	}

	m.structMetaCache.Store(t, meta)
	return meta
}

func resolveFieldName(field reflect.StructField) (name string, skip, explicit bool) {
	jsonTag := field.Tag.Get("json")
	if jsonTag == "-" {
		return "", true, false
	}
	if jsonTag != "" {
		tagName, _, _ := strings.Cut(jsonTag, ",")
		if tagName != "" {
			return tagName, false, true
		}
	}
	return field.Name, false, false
}

func derefForMask(v reflect.Value) (reflect.Value, bool) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return reflect.Value{}, false
		}
		v = v.Elem()
	}
	return v, true
}

func valueToString(v reflect.Value) string {
	if v.Kind() == reflect.String {
		return v.String()
	}
	return fmt.Sprint(v.Interface())
}

func callRedactor(v reflect.Value) (any, bool) {
	t := v.Type()
	if t.Implements(redactorType) {
		if (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) && v.IsNil() {
			return nil, true
		}
		return v.Interface().(Redactor).Redact(), true
	}
	if t.Kind() != reflect.Pointer && reflect.PointerTo(t).Implements(redactorType) {
		cp := reflect.New(t)
		cp.Elem().Set(v)
		return cp.Interface().(Redactor).Redact(), true
	}
	return nil, false
}

// =============================================================================
// Map-based Sanitize (for logs, audits, JSON payloads)
// =============================================================================

func (m *Masker) sanitizeValue(v reflect.Value, depth int, seen map[uintptr]bool) any {
	if depth >= m.getMaxDepth() {
		return m.getPlaceholder()
	}
	if redacted, ok := callRedactor(v); ok {
		return redacted
	}

	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return m.sanitizeValue(v.Elem(), depth+1, seen)
	case reflect.Pointer:
		return m.sanitizePointer(v, depth, seen)
	case reflect.Struct:
		return m.sanitizeStruct(v, depth, seen)
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		return m.sanitizeSequence(v, depth, seen)
	case reflect.Array:
		return m.sanitizeSequence(v, depth, seen)
	case reflect.Map:
		return m.sanitizeMap(v, depth, seen)
	default:
		return v.Interface()
	}
}

func (m *Masker) sanitizePointer(v reflect.Value, depth int, seen map[uintptr]bool) any {
	if v.IsNil() {
		return nil
	}
	ptr := v.Pointer()
	if seen == nil {
		seen = make(map[uintptr]bool, 4)
	}
	if seen[ptr] {
		return "<cycle>"
	}
	seen[ptr] = true
	defer delete(seen, ptr)
	return m.sanitizeValue(v.Elem(), depth+1, seen)
}

func (m *Masker) maskReflectedValue(fv reflect.Value, rule parsedRule, depth int) any {
	if depth >= m.getMaxDepth() {
		return m.getPlaceholder()
	}
	dv, ok := derefForMask(fv)
	if !ok {
		return nil
	}
	switch dv.Kind() {
	case reflect.Slice:
		if dv.IsNil() {
			return nil
		}
		if dv.Type().Elem().Kind() == reflect.Uint8 {
			return m.maskScalarString(string(dv.Bytes()), rule)
		}
		return m.maskSliceElements(dv, rule, depth+1)
	case reflect.Array:
		if dv.Type().Elem().Kind() == reflect.Uint8 {
			return m.redactFull(dv.Interface())
		}
		return m.maskSliceElements(dv, rule, depth+1)
	case reflect.Map:
		if dv.IsNil() {
			return nil
		}
		return m.maskMapElements(dv, rule, depth+1)
	case reflect.Struct:
		// Fail closed: never stringify a struct into partial string maskers.
		return m.redactFull(dv.Interface())
	default:
		if rule.action == actionFull {
			return m.redactFull(dv.Interface())
		}
		return m.applyParsedRule(valueToString(dv), rule)
	}
}

func (m *Masker) maskScalarString(s string, rule parsedRule) string {
	if rule.action == actionFull {
		return m.redactFull(s)
	}
	return m.applyParsedRule(s, rule)
}

func (m *Masker) maskSliceElements(v reflect.Value, rule parsedRule, depth int) []any {
	n := v.Len()
	out := make([]any, n)
	for i := range n {
		out[i] = m.maskReflectedValue(v.Index(i), rule, depth)
	}
	return out
}

func (m *Masker) maskMapElements(v reflect.Value, rule parsedRule, depth int) map[string]any {
	out := make(map[string]any, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		out[valueToString(iter.Key())] = m.maskReflectedValue(iter.Value(), rule, depth)
	}
	return out
}

func (m *Masker) sanitizeStruct(v reflect.Value, depth int, seen map[uintptr]bool) any {
	t := v.Type()
	if !m.HasSensitiveFields(t) {
		return v.Interface()
	}

	meta := m.getStructMeta(t)
	result := make(map[string]any, len(meta.fields))
	m.populateStructFields(result, v, meta, depth, seen, false)
	return result
}

func (m *Masker) populateStructFields(result map[string]any, v reflect.Value, meta *structMeta, depth int, seen map[uintptr]bool, skipExisting bool) {
	for i, fm := range meta.fields {
		if !fm.exported || fm.jsonSkip || fm.anonymous || fm.rule.action == actionOmit {
			continue
		}
		if skipExisting {
			if _, exists := result[fm.name]; exists {
				continue
			}
		}
		result[fm.name] = m.sanitizeField(v.Field(i), fm, depth, seen)
	}
	if !meta.hasAnonymous {
		return
	}
	for i, fm := range meta.fields {
		if fm.anonymous {
			m.flattenEmbedded(result, v.Field(i), depth+1, seen)
		}
	}
}

func (m *Masker) sanitizeField(fv reflect.Value, fm structFieldMeta, depth int, seen map[uintptr]bool) any {
	if fm.rule.action == actionNone {
		if fm.nestedSensitive {
			return m.sanitizeValue(fv, depth+1, seen)
		}
		return fv.Interface()
	}
	if fv.Kind() == reflect.String && fm.rule.action != actionFull {
		return m.applyParsedRule(fv.String(), fm.rule)
	}
	return m.maskReflectedValue(fv, fm.rule, depth)
}

func (m *Masker) flattenEmbedded(result map[string]any, fv reflect.Value, depth int, seen map[uintptr]bool) {
	if depth >= m.getMaxDepth() {
		return
	}
	if fv.Kind() == reflect.Pointer {
		if fv.IsNil() {
			return
		}
		ptr := fv.Pointer()
		if seen == nil {
			seen = make(map[uintptr]bool, 4)
		}
		if seen[ptr] {
			return
		}
		seen[ptr] = true
		defer delete(seen, ptr)
		fv = fv.Elem()
	}
	meta := m.getStructMeta(fv.Type())
	m.populateStructFields(result, fv, meta, depth, seen, true)
}

func (m *Masker) sanitizeSequence(v reflect.Value, depth int, seen map[uintptr]bool) any {
	n := v.Len()
	out := make([]any, n)
	for i := range n {
		out[i] = m.sanitizeValue(v.Index(i), depth+1, seen)
	}
	return out
}

func (m *Masker) sanitizeMap(v reflect.Value, depth int, seen map[uintptr]bool) any {
	if v.IsNil() {
		return nil
	}
	out := make(map[string]any, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		k := valueToString(iter.Key())
		val := iter.Value()
		if rule, ok := m.lookupKeyRule(k); ok {
			if rule.action == actionOmit {
				continue
			}
			out[k] = m.maskReflectedValue(val, rule, depth)
			continue
		}
		out[k] = m.sanitizeValue(val, depth+1, seen)
	}
	return out
}

// =============================================================================
// Type-preserving Struct/Container Clone (for API responses, DTOs, headers)
// =============================================================================

func applyRedactedValue(targetType reflect.Type, redacted any) reflect.Value {
	if redacted == nil {
		return reflect.Zero(targetType)
	}
	rv := reflect.ValueOf(redacted)
	if rv.Type().AssignableTo(targetType) {
		return rv
	}
	if rv.Kind() == targetType.Kind() && rv.Type().ConvertibleTo(targetType) {
		return rv.Convert(targetType)
	}
	// Fail closed: never return unredacted plaintext when Redact() returns a
	// type incompatible with the target Go type.
	return reflect.Zero(targetType)
}

func (m *Masker) cloneValue(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	if !m.HasSensitiveFields(v.Type()) {
		return v
	}
	if depth >= m.getMaxDepth() {
		return reflect.Zero(v.Type())
	}
	if redacted, ok := callRedactor(v); ok {
		return applyRedactedValue(v.Type(), redacted)
	}

	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		cloned := m.cloneValue(v.Elem(), depth+1, seen)
		out := reflect.New(v.Type()).Elem()
		out.Set(cloned)
		return out
	case reflect.Pointer:
		return m.clonePointer(v, depth, seen)
	case reflect.Struct:
		return m.cloneStruct(v, depth, seen)
	case reflect.Slice:
		return m.cloneSlice(v, depth, seen)
	case reflect.Array:
		return m.cloneArray(v, depth, seen)
	default:
		// Map is the only remaining sensitive kind after Redactor/struct/container checks.
		return m.cloneMap(v, depth, seen)
	}
}

func (m *Masker) clonePointer(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	if v.IsNil() {
		return v
	}
	ptr := v.Pointer()
	if seen == nil {
		seen = make(map[uintptr]reflect.Value, 4)
	}
	if prev, ok := seen[ptr]; ok {
		return prev
	}
	cp := reflect.New(v.Type().Elem())
	seen[ptr] = cp
	cp.Elem().Set(m.cloneValue(v.Elem(), depth+1, seen))
	return cp
}

func (m *Masker) cloneStruct(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	dst := reflect.New(v.Type()).Elem()
	dst.Set(v)
	m.cloneStructInto(dst, v, depth, seen)
	return dst
}

func (m *Masker) cloneStructInto(dst, src reflect.Value, depth int, seen map[uintptr]reflect.Value) {
	meta := m.getStructMeta(src.Type())
	for i, fm := range meta.fields {
		fv := src.Field(i)
		df := dst.Field(i)
		if !fm.exported {
			if fm.anonymous && fv.Kind() == reflect.Struct && fm.nestedSensitive {
				m.cloneStructInto(df, fv, depth+1, seen)
			}
			continue
		}
		switch fm.rule.action {
		case actionNone:
			if fm.nestedSensitive {
				df.Set(m.cloneValue(fv, depth+1, seen))
			}
		case actionOmit:
			df.SetZero()
		default:
			if fv.Kind() == reflect.String && fm.rule.action != actionFull {
				df.SetString(m.applyParsedRule(fv.String(), fm.rule))
				continue
			}
			m.setMaskedField(df, fv, fm.rule, depth)
		}
	}
}

func (m *Masker) maskScalarValue(dv reflect.Value, rule parsedRule) string {
	if rule.action == actionFull || dv.Kind() == reflect.Struct {
		return m.redactFull(dv.Interface())
	}
	return m.applyParsedRule(valueToString(dv), rule)
}

func (m *Masker) setMaskedField(dst, src reflect.Value, rule parsedRule, depth int) {
	if depth >= m.getMaxDepth() {
		dst.SetZero()
		return
	}
	dv, ok := derefForMask(src)
	if !ok {
		dst.SetZero()
		return
	}

	switch dst.Kind() {
	case reflect.String:
		dst.SetString(m.maskScalarValue(dv, rule))
	case reflect.Pointer:
		if dst.Type().Elem().Kind() == reflect.String {
			p := reflect.New(dst.Type().Elem())
			p.Elem().SetString(m.maskScalarValue(dv, rule))
			dst.Set(p)
			return
		}
		dst.SetZero()
	case reflect.Slice:
		m.setMaskedSlice(dst, dv, rule, depth)
	case reflect.Array:
		m.setMaskedArray(dst, dv, rule, depth)
	case reflect.Map:
		m.setMaskedMap(dst, dv, rule, depth)
	case reflect.Interface:
		m.setMaskedInterface(dst, dv, rule, depth)
	default:
		// Non-string concrete fields cannot hold a masked string safely; zero them out.
		dst.SetZero()
	}
}

func (m *Masker) setMaskedSlice(dst, dv reflect.Value, rule parsedRule, depth int) {
	if dv.IsNil() {
		dst.SetZero()
		return
	}
	if dst.Type().Elem().Kind() == reflect.Uint8 {
		dst.SetBytes([]byte(m.maskScalarString(string(dv.Bytes()), rule)))
		return
	}
	n := dv.Len()
	out := reflect.MakeSlice(dst.Type(), n, n)
	for i := range n {
		m.setMaskedField(out.Index(i), dv.Index(i), rule, depth+1)
	}
	dst.Set(out)
}

func (m *Masker) setMaskedArray(dst, dv reflect.Value, rule parsedRule, depth int) {
	if dst.Type().Elem().Kind() == reflect.Uint8 {
		dst.SetZero()
		return
	}
	out := reflect.New(dst.Type()).Elem()
	for i := range dv.Len() {
		m.setMaskedField(out.Index(i), dv.Index(i), rule, depth+1)
	}
	dst.Set(out)
}

func (m *Masker) setMaskedMap(dst, dv reflect.Value, rule parsedRule, depth int) {
	if dv.IsNil() {
		dst.SetZero()
		return
	}
	out := reflect.MakeMapWithSize(dst.Type(), dv.Len())
	elemType := dst.Type().Elem()
	iter := dv.MapRange()
	for iter.Next() {
		elemDst := reflect.New(elemType).Elem()
		m.setMaskedField(elemDst, iter.Value(), rule, depth+1)
		out.SetMapIndex(iter.Key(), elemDst)
	}
	dst.Set(out)
}

func (m *Masker) setMaskedInterface(dst, dv reflect.Value, rule parsedRule, depth int) {
	switch dv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		if dv.Type().AssignableTo(dst.Type()) {
			elem := reflect.New(dv.Type()).Elem()
			m.setMaskedField(elem, dv, rule, depth)
			dst.Set(elem)
			return
		}
		dst.SetZero()
	default:
		mv := reflect.ValueOf(m.maskScalarValue(dv, rule))
		if mv.Type().AssignableTo(dst.Type()) {
			dst.Set(mv)
			return
		}
		dst.SetZero()
	}
}

func (m *Masker) cloneSlice(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	if v.IsNil() {
		return v
	}
	n := v.Len()
	out := reflect.MakeSlice(v.Type(), n, n)
	for i := range n {
		out.Index(i).Set(m.cloneValue(v.Index(i), depth+1, seen))
	}
	return out
}

func (m *Masker) cloneArray(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	for i := range v.Len() {
		out.Index(i).Set(m.cloneValue(v.Index(i), depth+1, seen))
	}
	return out
}

func (m *Masker) cloneMap(v reflect.Value, depth int, seen map[uintptr]reflect.Value) reflect.Value {
	if v.IsNil() {
		return v
	}
	out := reflect.MakeMapWithSize(v.Type(), v.Len())
	elemType := v.Type().Elem()
	iter := v.MapRange()
	for iter.Next() {
		k := iter.Key()
		val := iter.Value()
		if rule, ok := m.lookupKeyRule(valueToString(k)); ok {
			if rule.action == actionOmit {
				continue
			}
			dst := reflect.New(elemType).Elem()
			m.setMaskedField(dst, val, rule, depth)
			out.SetMapIndex(k, dst)
			continue
		}
		out.SetMapIndex(k, m.cloneValue(val, depth+1, seen))
	}
	return out
}
