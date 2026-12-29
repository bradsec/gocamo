//go:build js && wasm

package main

import (
	"context"
	"encoding/json"
	"syscall/js"

	"github.com/bradsec/gocamo/internal/web"
)

func main() {
	js.Global().Set("renderCamo", js.FuncOf(render))
	js.Global().Set("encodeCamo", js.FuncOf(encode))
	select {}
}

func recoverError(result *any) {
	if recover() != nil {
		*result = map[string]any{"error": "Could not process this image."}
	}
}

func byteArray(data []byte) js.Value {
	out := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(out, data)
	return out
}

func render(_ js.Value, args []js.Value) (result any) {
	defer recoverError(&result)
	var opts web.Options
	if len(args) != 1 || args[0].Type() != js.TypeString || json.Unmarshal([]byte(args[0].String()), &opts) != nil {
		return map[string]any{"error": "Invalid pattern settings."}
	}
	img, block, err := web.Render(context.Background(), opts)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"width": opts.Width, "height": opts.Height, "blockSize": block, "pixels": byteArray(img.Pix)}
}

func encode(_ js.Value, args []js.Value) (result any) {
	defer recoverError(&result)
	if len(args) != 3 || !args[0].InstanceOf(js.Global().Get("Uint8Array")) || args[0].Length() > 4*web.MaxSide*web.MaxSide {
		return map[string]any{"error": "Invalid image data."}
	}
	w, h := args[1].Int(), args[2].Int()
	if float64(w) != args[1].Float() || float64(h) != args[2].Float() {
		return map[string]any{"error": "Use whole pixels for the width and height."}
	}
	pix := make([]byte, args[0].Length())
	js.CopyBytesToGo(pix, args[0])
	data, err := web.EncodePNG(pix, w, h)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"png": byteArray(data)}
}
