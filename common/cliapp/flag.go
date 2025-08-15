package cliapp

import (
	"fmt"
	"github.com/urfave/cli/v2"
)

type CloneableGeneric interface {
	cli.Generic
	Clone() any
}

func ProtectFlags(flags []cli.Flag) []cli.Flag {
	out := make([]cli.Flag, 0, len(flags))
	for _, f := range flags {
		fCopy, err := cloneFlag(f)
		if err != nil {
			panic(fmt.Errorf("克隆 flag %q 失败: %w", f.Names()[0], err))
		}
		out = append(out, fCopy)
	}
	return out
}

func cloneFlag(f cli.Flag) (cli.Flag, error) {
	switch typedFlag := f.(type) {
	case *cli.GenericFlag:
		// 必须克隆 Generic 类型，因为它是接口，直接赋值会导致默认值被污染。
		if genValue, ok := typedFlag.Value.(CloneableGeneric); ok {
			cpy := *typedFlag
			cpyVal, ok := genValue.Clone().(cli.Generic)
			if !ok {
				return nil, fmt.Errorf("克隆后的 Generic 值不是 Generic 类型: %T", typedFlag)
			}
			cpy.Value = cpyVal
			return &cpy, nil
		} else {
			return nil, fmt.Errorf("无法克隆 Generic 值: %T", typedFlag)
		}
	default:
		// 其他 flag 类型直接返回，注意并发场景下并不绝对安全。
		// urfave v3 版本有望修复此问题。
		return f, nil
	}
}
