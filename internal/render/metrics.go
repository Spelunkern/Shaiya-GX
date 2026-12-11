package render

// drawCalls counts the submissions of the current frame on the render thread.
var drawCalls int

func ResetDrawCalls() { drawCalls = 0 }
func DrawCalls() int  { return drawCalls }
