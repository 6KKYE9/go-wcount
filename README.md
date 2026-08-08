# go-wcount

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

统计文本的行数、单词数、字符数，零依赖。

## 用法

```bash
go run . "hello world 你好 世界"
echo "some text" | go run .
```

字符数按 `rune` 算，中文一个字算一个，不是按字节。单词按空白切分。
