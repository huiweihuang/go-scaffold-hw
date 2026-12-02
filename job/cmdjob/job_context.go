package cmdjob

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

type Context struct {
	name string
	args []string
	ctx  context.Context
	sets map[string]interface{}
}

func NewContext(ctx context.Context, name string, args ...string) *Context {
	return &Context{name: name, args: args, ctx: ctx}
}

// GetArgs 从命令行参数中获取参数
func (c *Context) GetArgs(obj interface{}) error {
	ref := reflect.TypeOf(obj)
	if ref.Kind() != reflect.Ptr {
		return fmt.Errorf("obj must be a pointer")
	}
	val := reflect.ValueOf(obj)
	if val.IsNil() {
		return fmt.Errorf("obj must be a pointer")
	}
	var table = make(map[string]string)
	for _, arg := range c.args {
		tmp := strings.Split(arg, "=")
		if len(tmp) != 2 {
			continue
		}
		table[tmp[0]] = tmp[1]
	}
	if len(table) == 0 {
		return nil
	}
	for i := 0; i < ref.Elem().NumField(); i++ {
		field := ref.Elem().Field(i)
		tag := field.Tag.Get("usage")
		if tag == "" {
			continue
		}
		if _, ok := table[tag]; !ok {
			continue
		}
		val.Elem().Field(i).SetString(table[tag])
	}
	return nil
}

// Get 获取上下文中的值
func (c *Context) Get(k string) (interface{}, bool) {
	if c.sets == nil {
		return nil, false
	}
	v, has := c.sets[k]
	return v, has
}

// Set 设置上下文中的值
func (c *Context) Set(k string, v interface{}) {
	if c.sets == nil {
		c.sets = make(map[string]interface{})
	}
	c.sets[k] = v
}

// GetContext 获取上下文
func (c *Context) GetContext() context.Context {
	if c.ctx == nil {
		c.ctx = context.Background()
	}
	return c.ctx
}
