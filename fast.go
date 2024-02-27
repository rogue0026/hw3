package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	easyjson "github.com/mailru/easyjson"
	jlexer "github.com/mailru/easyjson/jlexer"
	jwriter "github.com/mailru/easyjson/jwriter"
)

var (
	_ *json.RawMessage
	_ *jlexer.Lexer
	_ *jwriter.Writer
	_ easyjson.Marshaler
	// rAndroid = regexp.MustCompile("Android")
	// rMSIE    = regexp.MustCompile("MSIE")
)

type User struct {
	Browsers []string `json:"browsers"`
	Company  string   `json:"company"` // --
	Country  string   `json:"country"` // --
	Email    string   `json:"email"`   //
	Job      string   `json:"job"`     // --
	Name     string   `json:"name"`    //
	Phone    string   `json:"phone"`   // --
}

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {

	fmt.Fprintln(out, "found users:")

	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	seenBrowsers := make([]string, 0)
	uniqueBrowsers := 0
	rowNum := 0

	lineScanner := bufio.NewScanner(file)
	for lineScanner.Scan() {
		// fmt.Printf("%v %v\n", err, line)

		user := User{}

		err := user.UnmarshalJSON(lineScanner.Bytes())
		if err != nil {
			panic(err)
		}

		isAndroid := false
		isMSIE := false

		for i := 0; i < len(user.Browsers); i++ {
			notSeenBefore := false

			if strings.Contains(user.Browsers[i], "Android") {
				isAndroid = true
				notSeenBefore = true
			} else if strings.Contains(user.Browsers[i], "MSIE") {
				isMSIE = true
				notSeenBefore = true
			}
			for j := 0; j < len(seenBrowsers); j++ {
				if seenBrowsers[j] == user.Browsers[i] {
					notSeenBefore = false
				}
			}

			if notSeenBefore {
				// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
				seenBrowsers = append(seenBrowsers, user.Browsers[i])
				uniqueBrowsers++
			}
		}

		if !(isAndroid && isMSIE) {
			rowNum++
			continue
		}

		info := fmt.Sprintf("[%d] %s <%s>", rowNum, user.Name, strings.Replace(user.Email, "@", " [at] ", -1))
		fmt.Fprintln(out, info)
		rowNum++
	}

	fmt.Fprintln(out, "\nTotal unique browsers", len(seenBrowsers))
}

func easyjsonCce3d1beDecodeHw3Objects(in *jlexer.Lexer, out *User) {
	isTopLevel := in.IsStart()
	if in.IsNull() {
		if isTopLevel {
			in.Consumed()
		}
		in.Skip()
		return
	}
	in.Delim('{')
	for !in.IsDelim('}') {
		key := in.UnsafeFieldName(false)
		in.WantColon()
		if in.IsNull() {
			in.Skip()
			in.WantComma()
			continue
		}
		switch key {
		case "browsers":
			if in.IsNull() {
				in.Skip()
				out.Browsers = nil
			} else {
				in.Delim('[')
				if out.Browsers == nil {
					if !in.IsDelim(']') {
						out.Browsers = make([]string, 0, 4)
					} else {
						out.Browsers = []string{}
					}
				} else {
					out.Browsers = (out.Browsers)[:0]
				}
				for !in.IsDelim(']') {
					var v1 string
					v1 = string(in.String())
					out.Browsers = append(out.Browsers, v1)
					in.WantComma()
				}
				in.Delim(']')
			}
		case "company":
			out.Company = string(in.String())
		case "country":
			out.Country = string(in.String())
		case "email":
			out.Email = string(in.String())
		case "job":
			out.Job = string(in.String())
		case "name":
			out.Name = string(in.String())
		case "phone":
			out.Phone = string(in.String())
		default:
			in.SkipRecursive()
		}
		in.WantComma()
	}
	in.Delim('}')
	if isTopLevel {
		in.Consumed()
	}
}
func easyjsonCce3d1beEncodeHw3Objects(out *jwriter.Writer, in User) {
	out.RawByte('{')
	first := true
	_ = first
	{
		const prefix string = ",\"browsers\":"
		out.RawString(prefix[1:])
		if in.Browsers == nil && (out.Flags&jwriter.NilSliceAsEmpty) == 0 {
			out.RawString("null")
		} else {
			out.RawByte('[')
			for v2, v3 := range in.Browsers {
				if v2 > 0 {
					out.RawByte(',')
				}
				out.String(string(v3))
			}
			out.RawByte(']')
		}
	}
	{
		const prefix string = ",\"company\":"
		out.RawString(prefix)
		out.String(string(in.Company))
	}
	{
		const prefix string = ",\"country\":"
		out.RawString(prefix)
		out.String(string(in.Country))
	}
	{
		const prefix string = ",\"email\":"
		out.RawString(prefix)
		out.String(string(in.Email))
	}
	{
		const prefix string = ",\"job\":"
		out.RawString(prefix)
		out.String(string(in.Job))
	}
	{
		const prefix string = ",\"name\":"
		out.RawString(prefix)
		out.String(string(in.Name))
	}
	{
		const prefix string = ",\"phone\":"
		out.RawString(prefix)
		out.String(string(in.Phone))
	}
	out.RawByte('}')
}

// MarshalJSON supports json.Marshaler interface
func (v User) MarshalJSON() ([]byte, error) {
	w := jwriter.Writer{}
	easyjsonCce3d1beEncodeHw3Objects(&w, v)
	return w.Buffer.BuildBytes(), w.Error
}

// MarshalEasyJSON supports easyjson.Marshaler interface
func (v User) MarshalEasyJSON(w *jwriter.Writer) {
	easyjsonCce3d1beEncodeHw3Objects(w, v)
}

// UnmarshalJSON supports json.Unmarshaler interface
func (v *User) UnmarshalJSON(data []byte) error {
	r := jlexer.Lexer{Data: data}
	easyjsonCce3d1beDecodeHw3Objects(&r, v)
	return r.Error()
}

// UnmarshalEasyJSON supports easyjson.Unmarshaler interface
func (v *User) UnmarshalEasyJSON(l *jlexer.Lexer) {
	easyjsonCce3d1beDecodeHw3Objects(l, v)
}
