package loopvideo

type Mode string

const (
	ModeDuration Mode = "duration"
	ModeCount    Mode = "count"
)

type Request struct {
	InputDir    string `json:"inputDir"`
	OutputDir   string `json:"outputDir"`
	LoopTime    string `json:"loopTime"`    // ví dụ 00:00:10
	LoopCount   int    `json:"loopCount"`   // ví dụ 5
	Mode        Mode   `json:"mode"`        // duration | count
	Concurrency int    `json:"concurrency"` // số file xử lý đồng thời
	Render      bool   `json:"render"`      // luôn true cho chức năng mới
}

type FileResult struct {
	InputFile  string `json:"inputFile"`
	OutputFile string `json:"outputFile"`
	Success    bool   `json:"success"`
	Message    string `json:"message"`
}

type Result struct {
	Items []FileResult `json:"items,omitempty"`
	Error string       `json:"error,omitempty"`
}
