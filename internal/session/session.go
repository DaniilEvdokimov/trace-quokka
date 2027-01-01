// Package session defines the allowlisted facts that can cross the storage boundary.
package session

type Run struct {
	ID       string    `json:"id"`
	Source   string    `json:"source"`
	Status   string    `json:"status"`
	Turns    []Turn    `json:"turns"`
	Warnings []Warning `json:"warnings"`
	Dropped  int       `json:"omitted_warnings,omitempty"`
}

type Turn struct {
	Line    int      `json:"line"`
	Status  string   `json:"status"`
	Usage   *Usage   `json:"usage"`
	Actions []Action `json:"actions"`
}

type Usage struct {
	Input  *int64 `json:"input_tokens"`
	Cached *int64 `json:"cached_input_tokens"`
	Output *int64 `json:"output_tokens"`
}

type Action struct {
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	Line     int    `json:"line"`
	End      int    `json:"end_line,omitempty"`
	Exit     *int   `json:"exit_code,omitempty"`
	RepeatOf int    `json:"repeat_of,omitempty"`
	Changes  int    `json:"changes,omitempty"`
}

type Warning struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}
