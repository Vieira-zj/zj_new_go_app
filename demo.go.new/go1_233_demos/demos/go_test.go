package demos

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
	"time"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Demo: Struct

type hasId interface {
	getId() string
}

type staff struct {
	Id   string
	Name string
}

func (s staff) getId() string { return s.Id }

type employee struct {
	Id   string
	Role string
}

func (e *employee) getId() string { return e.Id }

func TestStructImpl(t *testing.T) {
	t.Run("struct impl", func(t *testing.T) {
		s := staff{
			Id:   "1",
			Name: "Foo",
		}
		var v any = s
		w, ok := v.(hasId)
		assert.True(t, ok)
		t.Log("id:", w.getId())
	})

	t.Run("struct ref impl", func(t *testing.T) {
		e := &employee{
			Id:   "2",
			Role: "tester",
		}
		var v any = e
		w, ok := v.(hasId)
		assert.True(t, ok)
		t.Log("id:", w.getId())
	})
}

type RectanglePb struct {
	Width  *int32
	Height *int32
}

func (r *RectanglePb) GetWidth() int32 {
	if r == nil || r.Width == nil {
		return 0
	}
	return *r.Width
}

func (r *RectanglePb) GetHeight() int32 {
	if r == nil || r.Height == nil {
		return 0
	}
	return *r.Height
}

type RectanglePbWrapped struct {
	*RectanglePb
}

func (w *RectanglePbWrapped) GetArea() int32 {
	if w == nil {
		return 0
	}
	return w.GetWidth() * w.GetHeight()
}

func TestStructPbWrapped(t *testing.T) {
	t.Run("rectangle pb wrapped", func(t *testing.T) {
		w, h := int32(10), int32(20)
		wrapped := &RectanglePbWrapped{
			RectanglePb: &RectanglePb{
				Width:  &w,
				Height: &h,
			},
		}
		t.Logf("width: %d, height: %d", wrapped.GetWidth(), wrapped.GetHeight())
		t.Log("area:", wrapped.GetArea())
	})
}

func TestStructEmbed(t *testing.T) {
	type Contact struct {
		Email string
		Phone string
	}
	type Employee struct {
		Name string
		Age  int
		Contact
	}

	e := Employee{
		Name:  "Foo",
		Age:   39,
		Email: "xxx@email.com",
	}
	t.Logf("name=%s, age=%d, email=%s", e.Name, e.Age, e.Email)
}

// No copy struct

type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

func TestNoCopyStruct(t *testing.T) {
	type Counter struct {
		_     noCopy
		value int
	}

	var c Counter
	x := c //nolint:copylocks
	t.Log("value:", x.value)
}

// No compare struct

func TestNoCompareStruct(t *testing.T) {
	// 声明在结构体的第一行, 作为首个字段
	// func, slice, map 属于不可比较类型
	// 长度为 0 的数组 [0]T 在内存布局中属于零大小类型
	type SafeAccount struct {
		_    [0]func()
		ID   int64
		Name string
	}

	t.Log("[0]func() size:", unsafe.Sizeof([0]func(){}))

	// s1 := SafeAccount{ID: 1, Name: "Foo"}
	// s2 := SafeAccount{ID: 1, Name: "Bar"}
	// t.Log(s1 == s2)
}

// Demo: Common

func TestCalculation(t *testing.T) {
	t.Run("minus uint", func(t *testing.T) {
		a, b := uint32(1), uint32(10)
		t.Log("minus uint32:", int(a-b)) // it will be overflow

		x, y := uint(1), uint(10)
		//nolint:gosec
		t.Log("minus uint:", int(x-y)) // it will be ok
	})

	t.Run("round float", func(t *testing.T) {
		f := 3.61
		t.Log("math floor", math.Floor(f))
		t.Log("math round", math.Round(f))

		f = 3.14169
		t.Log("round with 2 points:", strconv.FormatFloat(f, 'f', 2, 64))
		t.Log("round with 3 points:", strconv.FormatFloat(f, 'f', 3, 64))
	})
}

func TestVariableOp(t *testing.T) {
	toString := func(s any) string {
		// return s.(string) // panic: interface conversion
		if ret, ok := s.(string); ok {
			return ret
		}
		return "default"
	}

	t.Run("case1: type checking", func(t *testing.T) {
		i := 1
		t.Log("string:", toString(&i))
	})

	t.Run("case2: type checking", func(t *testing.T) {
		type CtxKey string
		ctx := context.TODO()
		val := ctx.Value(CtxKey("id")) // interface{} nil
		t.Log("string:", toString(val))
	})
}

type MyNumbers []string

func (n *MyNumbers) AppendOne(num string) {
	*n = append(*n, num) // here, need to use pointer
}

func TestSliceOp(t *testing.T) {
	t.Run("self type slice append", func(t *testing.T) {
		numbers := MyNumbers([]string{"1", "2"})
		numbers.AppendOne("11")
		numbers.AppendOne("12")
		t.Log("numbers:", numbers)
	})

	t.Run("slice case1: append when iterator", func(t *testing.T) {
		s := []int{1, 2, 3, 4, 5}
		for _, v := range s {
			t.Log("value:", v)
			if v == 2 || v == 4 {
				s = append(s, v+10, v+20, v+30)
			}
		}
		t.Log("slice:", s)
	})

	t.Run("slice case2: append when iterator", func(t *testing.T) {
		s := []int{1, 2, 3, 4, 5}
		for len(s) > 0 {
			v := s[0]
			t.Log("value:", v)
			if v == 2 || v == 4 {
				s = append(s, v+10)
			}
			s = s[1:]
		}
		t.Log("slice:", s)
	})

	t.Run("slice op: clip", func(t *testing.T) {
		data := []int{1, 2, 3, 4, 5}
		// 截取前 3 个元素, 并将 cap 收缩至与 len 相等
		sub := slices.Clip(data[:3])
		// append 会安全地触发新底层数组分配, 绝不污染 data
		result := append(sub, []int{11, 12}...)
		t.Log("sub slice with append:", result)
	})
}

// Demo: Nil Check

type MyError struct {
	Code    int
	Message string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("code=%d|message=%s", e.Code, e.Message)
}

var _ error = (*MyError)(nil)

func getMyError() error {
	var err *MyError
	return err
}

func TestNilValidate(t *testing.T) {
	t.Run("nil validate", func(t *testing.T) {
		var err1 error
		val := reflect.ValueOf(err1)
		t.Logf("err1 == nil:%v, is_valid:%v", err1 == nil, val.IsValid())

		var err2 *MyError
		val = reflect.ValueOf(err2)
		t.Logf("err1 == nil:%v, is_valid:%v, is_nil:%v, type:%v", err2 == nil, val.IsValid(), val.IsNil(), val.Type())

		// Go 的接口由两部分组成, 类型 (type) + 值 (value)
		err3 := getMyError()
		val = reflect.ValueOf(err3)
		t.Logf("err3 == nil:%v, is_nil:%v, type:%v", err3 == nil, val.IsNil(), val.Type())
	})
}

// Demo: Testing Modules

func TestQuickCheck(t *testing.T) {
	config := quick.Config{
		MaxCount: 1000,
	}
	f := func(x, y int) bool {
		return x+y == y+x
	}

	start := time.Now()
	err := quick.Check(f, &config)
	assert.NoError(t, err)
	t.Log("done, duration:", time.Since(start).Milliseconds())
}

// Demo: Built-In Modules

func TestBuiltInUtils(t *testing.T) {
	t.Run("clear slice and map", func(t *testing.T) {
		s := []int{1, 2, 3, 4, 5}
		clear(s)
		assert.Len(t, s, 5)
		t.Log("slice after clear:", s)

		m := map[string]int{"one": 1, "two": 2, "three": 3}
		clear(m)
		assert.Len(t, m, 0)
		t.Log("map after clear:", m)
	})

	t.Run("cmp or", func(t *testing.T) {
		// 返回第一个非空字符串
		result := cmp.Or(os.Getenv("SOME_VARIABLE"), "default")
		t.Log("env:", result)
	})
}

func TestSlicesUtil(t *testing.T) {
	t.Run("slices concat", func(t *testing.T) {
		s := slices.Concat([]int{1, 2}, []int{3}, []int{7, 8, 9})
		t.Log("concat slice:", s)
	})

	t.Run("slices contains", func(t *testing.T) {
		assert := assert.New(t)
		s := []int{1, 2, 3}
		ok := slices.Contains(s, 2)
		assert.True(ok)

		ok = slices.Contains(s, 4)
		assert.False(ok)
	})

	t.Run("slices grow", func(t *testing.T) {
		s := []int{11, 12, 13}

		limit := 6
		s = slices.Grow(s, limit)

		for i := range limit {
			s = append(s, i+1)
		}
		t.Log("slice after grow:", s)
	})

	t.Run("get array from slices", func(t *testing.T) {
		getArray := func(s []int) ([3]int, error) {
			if len(s) < 3 {
				return [3]int{}, fmt.Errorf("slice too short: %d", len(s))
			}
			// 返回复制 slice 值. 后面修改 s, 不会影响返回的数组
			return [3]int(s[:3]), nil
		}

		s := []int{1, 2, 3, 4, 5}
		result, err := getArray(s)
		assert.NoError(t, err)
		t.Log("array:", result)
	})
}

func TestSlicesSort(t *testing.T) {
	t.Run("sort numbers", func(t *testing.T) {
		s := []uint32{21, 22, 1, 2, 3, 4}
		slices.SortFunc(s, func(a, b uint32) int {
			// return int(a - b) // it will be overflow
			return cmp.Compare(a, b)
		})
		t.Log("sorted uint32 slice:", s)
	})

	t.Run("multiple fields sort", func(t *testing.T) {
		type User struct {
			Name  string
			Score int
		}
		users := []User{
			{"Carol", 90},
			{"Alice", 95},
			{"Bob", 80},
		}

		slices.SortFunc(users, func(a, b User) int {
			return cmp.Or(
				cmp.Compare(a.Score, b.Score),
				strings.Compare(a.Name, b.Name),
			)
		})
		t.Log("sort users:", users)
	})

	t.Run("sorted iter.Seq", func(t *testing.T) {
		scores := map[string]int{
			"Carol": 90,
			"Alice": 95,
			"Bob":   80,
		}
		names := slices.Sorted(maps.Keys(scores))
		t.Log("names:", names)
	})
}

func TestIteratorOp(t *testing.T) {
	counter := func(n int) iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := range n {
				if !yield(i) {
					return
				}
			}
		}
	}

	t.Run("push iterator", func(t *testing.T) {
		for i := range counter(3) {
			t.Log("number:", i)
		}
	})

	t.Run("pull interator", func(t *testing.T) {
		// pull in 2 batch
		next, stop := iter.Pull(counter(10))
		defer stop()

		t.Log("1st batch")
		for range 6 {
			if v, ok := next(); ok {
				t.Log("number:", v)
			}
		}

		t.Log("2nd batch")
		for v, ok := next(); ok; v, ok = next() {
			t.Log("number:", v)
		}
	})

	t.Run("slice iterator", func(t *testing.T) {
		slice := []int{1, 2, 3}
		it := slices.All(slice)
		for idx, val := range it {
			t.Logf("index=%d, value=%d\n", idx, val)
		}
	})

	t.Run("map iterator", func(t *testing.T) {
		s := []string{"zero", "one", "two"}
		it := slices.All(s)
		m := maps.Collect(it)
		assert.Equal(t, 3, len(m))
		t.Logf("map: %+v", m)
	})
}

func TestStringsUtil(t *testing.T) {
	t.Run("string cut", func(t *testing.T) {
		s := "hello||world"
		before, after, found := strings.Cut(s, "||")
		if found {
			t.Logf("before=%s, after=%s", before, after)
		} else {
			t.Log("delimiter not found")
		}
	})

	t.Run("string cut last", func(t *testing.T) {
		before, after, found := strings.CutLast("archive.tar.gz", ".")
		assert.True(t, found)
		t.Logf("before=%s, after=%s", before, after)

		// CutLast 子 str 与原 str 共享底层内存. 如果原 str 是一整段几 MB 的响应体, 只切出末尾几个字符并长期持有, 整段内存都无法释放
		// 必要时用 strings.Clone 断开引用
		cp := strings.Clone(after)
		t.Log("copied after:", cp)
	})

	t.Run("string lines", func(t *testing.T) {
		// strings.Split: all line headers (slice) in memory
		// strings.Lines: only one line in memory
		// bufio.Scanner: stream read, but only support max 64KB of line
		content := `line1
line2
line3
`
		t.Log("split lines:")
		for line := range strings.Lines(content) {
			if line = strings.TrimSuffix(line, "\n"); len(line) > 0 {
				t.Log(line)
			}
		}
	})
}

func TestTimeUtil(t *testing.T) {
	t.Run("time parse", func(t *testing.T) {
		s := "250ms"
		ti, err := time.ParseDuration(s)
		assert.NoError(t, err)
		t.Log("time:", ti.String())
	})

	t.Run("loop by time ticker", func(t *testing.T) {
		ctx, cancel := context.WithTimeoutCause(t.Context(), 3*time.Second, fmt.Errorf("timeout exceed"))
		defer cancel()

		tick := time.NewTicker(time.Second)
		defer tick.Stop()

		for range 10 {
			select {
			case <-ctx.Done():
				t.Logf("cancel: err=%v, cause=%v", ctx.Err(), context.Cause(ctx))
				return
			case <-tick.C:
				t.Log("after 1 second")
			}
		}
		t.Log("finished")
	})
}

func TestOsUtil(t *testing.T) {
	t.Run("os tmp dir", func(t *testing.T) {
		t.Log("tmp dir:", os.TempDir())
	})

	t.Run("os exec", func(t *testing.T) {
		path, err := os.Executable()
		assert.NoError(t, err)
		t.Log("exec path:", path)
	})

	t.Run("os open root", func(t *testing.T) {
		root, err := os.OpenRoot("/tmp/test")
		require.NoError(t, err)

		// ops base on root dir
		b, err := root.ReadFile("output.json")
		assert.NoError(t, err)
		t.Log("read file:\n", string(b))
	})
}

func TestFilePathUtil(t *testing.T) {
	t.Run("search files in dir", func(t *testing.T) {
		// glob 不支持多级目录
		dir := filepath.Join(os.Getenv("HOME"), "Downloads/tmp/")
		names, err := filepath.Glob(dir + "*.yml")
		assert.NoError(t, err)

		if len(names) > 0 {
			t.Log("yml files:")
			for _, name := range names {
				t.Log(name)
			}
		}
	})
}
