package main

import "testing"

func TestCountText(t *testing.T) {
	l, w, c := countText("hello world\n你好 世界\n")
	if l != 2 {
		t.Errorf("行数期望 2, 得到 %d", l)
	}
	if w != 4 {
		t.Errorf("词数期望 4, 得到 %d", w)
	}
	if c != len([]rune("hello world\n你好 世界\n")) {
		t.Errorf("字数不对: %d", c)
	}
}

func TestCountTextEmpty(t *testing.T) {
	l, w, c := countText("")
	if l != 0 || w != 0 || c != 0 {
		t.Errorf("空串应全 0, 得到 %d %d %d", l, w, c)
	}
}
