package main

import (
    "net/http/httptest"
    "testing"
)

func TestRoutes(t *testing.T) {
    for _, test := range []struct{method, path string; code int}{
        {"GET","/health",200}, {"POST","/health",405}, {"GET","/missing",404},
    } {
        w := httptest.NewRecorder()
        routes().ServeHTTP(w,httptest.NewRequest(test.method,test.path,nil))
        if w.Code != test.code { t.Errorf("%s %s: %d", test.method,test.path,w.Code) }
    }
}
