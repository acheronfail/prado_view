package telemetry

import "time"

// ECUAction records intent and observed outcome separately. A failed ACK
// does not prove a write was rejected. These events must survive even when no
// further telemetry sample can be acquired.
type ECUAction struct {
	CalibrationModeRejections []CalibrationModeRejection `json:"calibration_mode_rejections,omitempty"`
	CompletedAt               *time.Time                 `json:"completed_at,omitempty"`
	CalibrationCommands       []CalibrationCommand       `json:"calibration_commands,omitempty"`
	CalibrationPolls          []CalibrationPoll          `json:"calibration_polls,omitempty"`
	CalibrationReadbackSHA256 string                     `json:"calibration_readback_sha256,omitempty"`
	Backup                    string                     `json:"configuration_backup,omitempty"`
	Kind                      string                     `json:"kind"`
	Time                      time.Time                  `json:"time"`
	Operation                 string                     `json:"operation"`
	Channel                   string                     `json:"channel,omitempty"`
	Mask                      uint16                     `json:"requested_mask"`
	Baseline                  *uint16                    `json:"baseline_mask,omitempty"`
	Readback                  *uint16                    `json:"readback_mask,omitempty"`
	WriteAttempted            bool                       `json:"write_attempted"`
	Acknowledged              bool                       `json:"acknowledged"`
	Result                    string                     `json:"result"`
	Error                     string                     `json:"error,omitempty"`
	Expires                   time.Time                  `json:"expires,omitempty"`
	Parameters                []Parameter                `json:"parameters,omitempty"`
	Packets                   []Packet                   `json:"packets,omitempty"`
	Simulated                 bool                       `json:"simulated"`
	Before                    *Diagnosis                 `json:"before,omitempty"`
	After                     *Diagnosis                 `json:"after,omitempty"`
	Finalized                 bool                       `json:"finalized,omitempty"`
	Reconnected               bool                       `json:"reconnected,omitempty"`
	CompleteConfiguration     bool                       `json:"complete_configuration,omitempty"`
	Started                   bool                       `json:"started,omitempty"`
	Writes                    []ActionWrite              `json:"writes,omitempty"`
	Fuel                      string                     `json:"fuel,omitempty"`
	ObservedMode              string                     `json:"observed_mode,omitempty"`
	Bank                      int                        `json:"bank,omitempty"`
	Enabled                   bool                       `json:"enabled,omitempty"`
}

type CalibrationCommand struct {
	Operation    string    `json:"operation"`
	Time         time.Time `json:"time"`
	ReplyHex     string    `json:"reply_hex,omitempty"`
	Acknowledged bool      `json:"acknowledged"`
}

type CalibrationPoll struct {
	Time time.Time `json:"time"`
	Hex  string    `json:"hex"`
}

// InjectorAction preserves source compatibility for the initial recording API.
type InjectorAction = ECUAction

type ActionWrite struct {
	Record       uint16    `json:"record"`
	Index        *uint16   `json:"index,omitempty"`
	Column       *uint16   `json:"column,omitempty"`
	Vector       bool      `json:"vector,omitempty"`
	Hex          string    `json:"payload_hex"`
	Time         time.Time `json:"time"`
	Acknowledged bool      `json:"acknowledged"`
}

type InjectorStatus struct {
	Kind      string    `json:"kind,omitempty"`
	Mask      uint16    `json:"mask"`
	Supported bool      `json:"supported"`
	State     string    `json:"state"`
	Channel   string    `json:"channel,omitempty"`
	Expires   time.Time `json:"expires,omitempty"`
}

// CalibrationModeRejection retains the aligned negative reply for runtime217.
// It is never inserted into Parameters as a fabricated successful mode value.
type CalibrationModeRejection struct {
	Time       time.Time `json:"time"`
	Status     byte      `json:"status"`
	PayloadHex string    `json:"payload_hex"`
}
