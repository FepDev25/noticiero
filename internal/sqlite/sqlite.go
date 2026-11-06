// Package sqlite provides the small prepared-statement surface used by the store.
package sqlite

/*
#cgo pkg-config: sqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bind_text(sqlite3_stmt *s,int i,const char *v){return sqlite3_bind_text(s,i,v,-1,SQLITE_TRANSIENT);}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

type Conn struct{ ptr *C.sqlite3 }

func Open(path string) (*Conn, error) {
	s := C.CString(path)
	defer C.free(unsafe.Pointer(s))
	c := &Conn{}
	if C.sqlite3_open_v2(s, &c.ptr, C.SQLITE_OPEN_READWRITE|C.SQLITE_OPEN_CREATE|C.SQLITE_OPEN_FULLMUTEX, nil) != C.SQLITE_OK {
		err := c.err()
		c.Close()
		return nil, err
	}
	C.sqlite3_busy_timeout(c.ptr, 5000)
	return c, nil
}
func (c *Conn) err() error {
	if c.ptr == nil {
		return errors.New("base de datos cerrada")
	}
	return errors.New(C.GoString(C.sqlite3_errmsg(c.ptr)))
}
func (c *Conn) Close() error {
	if c.ptr == nil {
		return nil
	}
	if C.sqlite3_close(c.ptr) != C.SQLITE_OK {
		return c.err()
	}
	c.ptr = nil
	return nil
}
func (c *Conn) Script(sql string) error {
	if c.ptr == nil {
		return c.err()
	}
	s := C.CString(sql)
	defer C.free(unsafe.Pointer(s))
	if C.sqlite3_exec(c.ptr, s, nil, nil, nil) != C.SQLITE_OK {
		return c.err()
	}
	return nil
}
func (c *Conn) prepare(query string, args []any) (*C.sqlite3_stmt, error) {
	if c.ptr == nil {
		return nil, c.err()
	}
	q := C.CString(query)
	defer C.free(unsafe.Pointer(q))
	var stmt *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(c.ptr, q, -1, &stmt, nil) != C.SQLITE_OK {
		return nil, c.err()
	}
	for i, arg := range args {
		var rc C.int
		switch v := arg.(type) {
		case nil:
			rc = C.sqlite3_bind_null(stmt, C.int(i+1))
		case bool:
			if v {
				rc = C.sqlite3_bind_int64(stmt, C.int(i+1), 1)
			} else {
				rc = C.sqlite3_bind_int64(stmt, C.int(i+1), 0)
			}
		case int:
			rc = C.sqlite3_bind_int64(stmt, C.int(i+1), C.sqlite3_int64(v))
		case int64:
			rc = C.sqlite3_bind_int64(stmt, C.int(i+1), C.sqlite3_int64(v))
		default:
			s := C.CString(fmt.Sprint(arg))
			rc = C.bind_text(stmt, C.int(i+1), s)
			C.free(unsafe.Pointer(s))
		}
		if rc != C.SQLITE_OK {
			C.sqlite3_finalize(stmt)
			return nil, c.err()
		}
	}
	return stmt, nil
}
func (c *Conn) Exec(query string, args ...any) error {
	s, err := c.prepare(query, args)
	if err != nil {
		return err
	}
	defer C.sqlite3_finalize(s)
	if C.sqlite3_step(s) != C.SQLITE_DONE {
		return c.err()
	}
	return nil
}
func (c *Conn) Query(query string, args ...any) ([][]string, error) {
	s, err := c.prepare(query, args)
	if err != nil {
		return nil, err
	}
	defer C.sqlite3_finalize(s)
	out := [][]string{}
	for {
		rc := C.sqlite3_step(s)
		if rc == C.SQLITE_DONE {
			return out, nil
		}
		if rc != C.SQLITE_ROW {
			return nil, c.err()
		}
		row := make([]string, int(C.sqlite3_column_count(s)))
		for i := range row {
			p := C.sqlite3_column_text(s, C.int(i))
			if p != nil {
				row[i] = C.GoString((*C.char)(unsafe.Pointer(p)))
			}
		}
		out = append(out, row)
	}
}
