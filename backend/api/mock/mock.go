// Package mock — минимальная замена testify/mock для этих тестов:
// достаточно On(...).Return(...).Once(), Called(...) и AssertExpectations(t).
package mock

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type anythingMatcher struct{}

var Anything = anythingMatcher{}

type matcherFunc func(actual any) bool

func (f matcherFunc) matches(actual any) bool { return f(actual) }

// MatchedBy создаёт matcher из предиката по аргументу ожидаемого типа.
func MatchedBy[T any](predicate func(T) bool) any {
	return matcherFunc(func(actual any) bool {
		value, ok := actual.(T)
		return ok && predicate(value)
	})
}

type Arguments []any

func (a Arguments) Get(index int) any {
	if index < 0 || index >= len(a) {
		return nil
	}
	return a[index]
}

func (a Arguments) Error(index int) error {
	if index < 0 || index >= len(a) || a[index] == nil {
		return nil
	}
	return a[index].(error)
}

type expectation struct {
	method  string
	args    []any
	returns []any
	repeat  int // 0 = не ограничено, 1 после .Once()
	called  int
}

type Call struct {
	exp *expectation
}

func (c *Call) Return(values ...any) *Call {
	c.exp.returns = values
	return c
}

func (c *Call) Once() *Call {
	c.exp.repeat = 1
	return c
}

type Mock struct {
	expectations []*expectation
}

func (m *Mock) On(methodName string, args ...any) *Call {
	exp := &expectation{method: methodName, args: args}
	m.expectations = append(m.expectations, exp)
	return &Call{exp: exp}
}

func matchValue(expected, actual any) bool {
	if _, ok := expected.(anythingMatcher); ok {
		return true
	}
	if matcher, ok := expected.(interface{ matches(any) bool }); ok {
		return matcher.matches(actual)
	}
	return reflect.DeepEqual(expected, actual)
}

func (m *Mock) Called(args ...any) Arguments {
	pc, _, _, ok := runtime.Caller(1)
	method := ""
	if ok {
		if fn := runtime.FuncForPC(pc); fn != nil {
			name := fn.Name()
			if dot := strings.LastIndex(name, "."); dot >= 0 {
				method = name[dot+1:]
			}
		}
	}

	for _, exp := range m.expectations {
		if exp.method != method || len(exp.args) != len(args) || (exp.repeat > 0 && exp.called >= exp.repeat) {
			continue
		}
		allMatch := true
		for i := range args {
			if !matchValue(exp.args[i], args[i]) {
				allMatch = false
				break
			}
		}
		if allMatch {
			exp.called++
			return Arguments(exp.returns)
		}
	}

	panic(fmt.Sprintf("mock: unexpected call %s(%v)", method, args))
}

func (m *Mock) AssertExpectations(t *testing.T) bool {
	t.Helper()
	ok := true
	for _, exp := range m.expectations {
		if exp.repeat > 0 && exp.called < exp.repeat {
			t.Errorf("mock: expected %s to be called %d time(s), got %d", exp.method, exp.repeat, exp.called)
			ok = false
		}
		if exp.repeat == 0 && exp.called == 0 {
			t.Errorf("mock: expected %s to be called at least once", exp.method)
			ok = false
		}
	}
	return ok
}
