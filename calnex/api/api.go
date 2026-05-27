/*
Copyright (c) Facebook, Inc. and its affiliates.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package api

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/go-ini/ini"
)

// API is struct for accessing calnex API
type API struct {
	Client *http.Client
	source string
}

// Status is a struct representing Calnex status JSON response
type Status struct {
	ChannelLinksReady bool
	IPAddressReady    bool
	MeasurementActive bool
	MeasurementReady  bool
	ModulesReady      bool
	ReferenceReady    bool
	IsRecoveryMode    bool
}

// InstrumentStatus is a struct representing Calnex instrument status JSON response
type InstrumentStatus struct {
	Channels       map[Channel]ChannelStatus
	Modules        map[Channel]ModuleStatus
	IsRecoveryMode bool `json:"isRecoveryMode"`
}

// ChannelStatus is a struct representing Calnex channel instrument status
type ChannelStatus struct {
	Progress int
	Slot     string
	State    string
	Type     string
}

// ModuleStatus is a struct representing Calnex channel module status
type ModuleStatus struct {
	Channels []string
	Progress int
	State    string
	Type     string
}

// Result is a struct representing Calnex result JSON response
type Result struct {
	Result  bool
	Message string
}

// Version is a struct representing Calnex version JSON response
type Version struct {
	Firmware string
}

// Uptime is a struct representing Calnex uptime JSON response
type Uptime struct {
	Uptime int64
}

// SystemMonitor is a struct representing Calnex system monitor JSON response
type SystemMonitor struct {
	CPUUsage        float64 `json:"cpu_usage"`
	FreeMemory      int     `json:"free_memory"`
	InstalledMemory int     `json:"installed_memory"`
	MemoryUsage     int     `json:"memory_usage"`
	Threads         int
}

// GNSS is a struct representing Calnex GNSS JSON response
type GNSS struct {
	AntennaStatus         string
	Locked                bool
	LockedSatellites      int
	SurveyComplete        bool
	SurveyPercentComplete int
}

// PowerSupply is a struct representing a single power supply unit
type PowerSupply struct {
	CommsGood  bool `json:"comms_good"`
	Name       string
	StatusGood bool `json:"status_good"`
}

// PowerSupplyStatus is a struct representing Calnex Power Supply JSON response
type PowerSupplyStatus struct {
	PowerSupplyGood bool `json:"power_supply_good"`
	Supplies        []PowerSupply
}

// RBStatus is a struct representing Calnex Rubidium clock status JSON response
type RBStatus struct {
	RBState     int    `json:"state"`
	RBStateName string `json:"state_name"`
}

// Channel is a Calnex channel object
type Channel string

// Channels is a list of Channel
type Channels []Channel

// Calnex Status constants
const (
	ON  = "On"
	OFF = "Off"
	YES = "Yes"
	NO  = "No"

	DISABLED = "Disabled"

	DHCP     = "DHCP"
	TE       = "te"
	TWOWAYTE = "2wayte"
	RSFEC    = "RS-FEC"
	INTERVAL = "1 packet/16 s"
	CHANNEL1 = "Channel 1"
	IPV6     = "UDP/IPv6"
	INTERNAL = "Internal"
	SPTP     = "SPTP_V2.1"
)

// Available Calnex channels
const (
	ChannelA    Channel = "A"
	ChannelB    Channel = "B"
	ChannelC    Channel = "C"
	ChannelD    Channel = "D"
	ChannelE    Channel = "E"
	ChannelF    Channel = "F"
	ChannelONE  Channel = "1"
	ChannelTWO  Channel = "2"
	ChannelREF  Channel = "REF"
	ChannelVP1  Channel = "VP1"
	ChannelVP2  Channel = "VP2"
	ChannelVP3  Channel = "VP3"
	ChannelVP4  Channel = "VP4"
	ChannelVP5  Channel = "VP5"
	ChannelVP6  Channel = "VP6"
	ChannelVP7  Channel = "VP7"
	ChannelVP8  Channel = "VP8"
	ChannelVP9  Channel = "VP9"
	ChannelVP10 Channel = "VP10"
	ChannelVP11 Channel = "VP11"
	ChannelVP12 Channel = "VP12"
	ChannelVP13 Channel = "VP13"
	ChannelVP14 Channel = "VP14"
	ChannelVP15 Channel = "VP15"
	ChannelVP16 Channel = "VP16"
	ChannelVP17 Channel = "VP17"
	ChannelVP18 Channel = "VP18"
	ChannelVP19 Channel = "VP19"
	ChannelVP20 Channel = "VP20"
	ChannelVP21 Channel = "VP21"
	ChannelVP22 Channel = "VP22"
	ChannelVP23 Channel = "VP23"
	ChannelVP24 Channel = "VP24"
	ChannelVP25 Channel = "VP25"
	ChannelVP26 Channel = "VP26"
	ChannelVP27 Channel = "VP27"
	ChannelVP28 Channel = "VP28"
	ChannelVP29 Channel = "VP29"
	ChannelVP30 Channel = "VP30"
	ChannelVP31 Channel = "VP31"
	ChannelVP32 Channel = "VP32"
)

// MeasureChannelDatatypeMap is a Map of the measurement channels to the data type.
// Only channels used for measurements defined here
var MeasureChannelDatatypeMap = map[Channel]string{
	ChannelA:    TE,
	ChannelB:    TE,
	ChannelC:    TE,
	ChannelD:    TE,
	ChannelE:    TE,
	ChannelF:    TE,
	ChannelVP1:  TWOWAYTE,
	ChannelVP2:  TWOWAYTE,
	ChannelVP3:  TWOWAYTE,
	ChannelVP4:  TWOWAYTE,
	ChannelVP5:  TWOWAYTE,
	ChannelVP6:  TWOWAYTE,
	ChannelVP7:  TWOWAYTE,
	ChannelVP8:  TWOWAYTE,
	ChannelVP9:  TWOWAYTE,
	ChannelVP10: TWOWAYTE,
	ChannelVP11: TWOWAYTE,
	ChannelVP12: TWOWAYTE,
	ChannelVP13: TWOWAYTE,
	ChannelVP14: TWOWAYTE,
	ChannelVP15: TWOWAYTE,
	ChannelVP16: TWOWAYTE,
	ChannelVP17: TWOWAYTE,
	ChannelVP18: TWOWAYTE,
	ChannelVP19: TWOWAYTE,
	ChannelVP20: TWOWAYTE,
	ChannelVP21: TWOWAYTE,
	ChannelVP22: TWOWAYTE,
	ChannelVP23: TWOWAYTE,
	ChannelVP24: TWOWAYTE,
	ChannelVP25: TWOWAYTE,
	ChannelVP26: TWOWAYTE,
	ChannelVP27: TWOWAYTE,
	ChannelVP28: TWOWAYTE,
	ChannelVP29: TWOWAYTE,
	ChannelVP30: TWOWAYTE,
	ChannelVP31: TWOWAYTE,
	ChannelVP32: TWOWAYTE,
}

// channelCalnexToInt is a map of Calnex channels to a int variant
var channelCalnexToInt = map[Channel]int{
	ChannelA:    0,
	ChannelB:    1,
	ChannelC:    2,
	ChannelD:    3,
	ChannelE:    4,
	ChannelF:    5,
	ChannelONE:  6,
	ChannelTWO:  7,
	ChannelREF:  8,
	ChannelVP1:  9,
	ChannelVP2:  10,
	ChannelVP3:  11,
	ChannelVP4:  12,
	ChannelVP5:  13,
	ChannelVP6:  14,
	ChannelVP7:  15,
	ChannelVP8:  16,
	ChannelVP9:  17,
	ChannelVP10: 18,
	ChannelVP11: 19,
	ChannelVP12: 20,
	ChannelVP13: 21,
	ChannelVP14: 22,
	ChannelVP15: 23,
	ChannelVP16: 24,
	ChannelVP17: 25,
	ChannelVP18: 26,
	ChannelVP19: 27,
	ChannelVP20: 28,
	ChannelVP21: 29,
	ChannelVP22: 30,
	ChannelVP23: 31,
	ChannelVP24: 32,
	ChannelVP25: 33,
	ChannelVP26: 34,
	ChannelVP27: 35,
	ChannelVP28: 36,
	ChannelVP29: 37,
	ChannelVP30: 38,
	ChannelVP31: 39,
	ChannelVP32: 40,
}

// channelFromInt is a map of String channels to a Calnex variant
var channelFromInt = map[int]Channel{
	0:  ChannelA,
	1:  ChannelB,
	2:  ChannelC,
	3:  ChannelD,
	4:  ChannelE,
	5:  ChannelF,
	6:  ChannelONE,
	7:  ChannelTWO,
	8:  ChannelREF,
	9:  ChannelVP1,
	10: ChannelVP2,
	11: ChannelVP3,
	12: ChannelVP4,
	13: ChannelVP5,
	14: ChannelVP6,
	15: ChannelVP7,
	16: ChannelVP8,
	17: ChannelVP9,
	18: ChannelVP10,
	19: ChannelVP11,
	20: ChannelVP12,
	21: ChannelVP13,
	22: ChannelVP14,
	23: ChannelVP15,
	24: ChannelVP16,
	25: ChannelVP17,
	26: ChannelVP18,
	27: ChannelVP19,
	28: ChannelVP20,
	29: ChannelVP21,
	30: ChannelVP22,
	31: ChannelVP23,
	32: ChannelVP24,
	33: ChannelVP25,
	34: ChannelVP26,
	35: ChannelVP27,
	36: ChannelVP28,
	37: ChannelVP29,
	38: ChannelVP30,
	39: ChannelVP31,
	40: ChannelVP32,
}

// ChannelFromInt returns channel from int
func ChannelFromInt(value int) (*Channel, error) { _ = "STUB: not implemented"; return nil, nil }

// ChannelFromString returns channel from string
func ChannelFromString(value string) (*Channel, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalText channel from string version
func (c *Channel) UnmarshalText(value []byte) error { _ = "STUB: not implemented"; return nil }

// Calnex returns calnex friendly channel name like 1 or 7
func (c Channel) Calnex() int { _ = "STUB: not implemented"; return 0 }

// CalnexAPI returns channel name in API format like "ch2"
func (c Channel) CalnexAPI() string { _ = "STUB: not implemented"; return "" }

// Set Channel to Channels
func (cs *Channels) Set(channel string) error { _ = "STUB: not implemented"; return nil }

// String returns all channels
func (cs *Channels) String() string { _ = "STUB: not implemented"; return "" }

// Type is required by the cobra.Value interface
func (cs *Channels) Type() string {
	_ = "STUB: not implemented"

	// Probe is a Calnex probe protocol
	return ""
}

type Probe string

// Probe numbers by calnex
const (
	ProbePTP Probe = "PTP"
	ProbeNTP Probe = "NTP"
	ProbePPS Probe = "PPS"
)

// probeCalnexToProbe is a map of Calnex to a probe variant
var probeCalnexAPIToProbe = map[string]Probe{
	"0":     ProbePTP,
	"2":     ProbeNTP,
	"1 PPS": ProbePPS,
}

// probeToCalnexName is a map of probe to a Calnex specific name
var probeToCalnexName = map[Probe]string{
	ProbePTP: "PTP",
	ProbeNTP: "NTP",
	ProbePPS: "1 PPS",
}

// probeToServerType is a map of probe to Calnex server name
var probeToServerType = map[Probe]string{
	ProbePTP: "master_ip_ipv6",
	ProbeNTP: "server_ip_ipv6",
	ProbePPS: "server_ip",
}

// ErrInteralError is returned when Calnex returns 500 Internal server error
var ErrInternalError = errors.New("500 Internal server error")

// ProbeFromString returns Channel object from String version
func ProbeFromString(value string) (*Probe, error) { _ = "STUB: not implemented"; return nil, nil }

// ProbeFromCalnex returns Channel object from String version
func ProbeFromCalnex(calnex string) (*Probe, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalText probe from string version
func (p *Probe) UnmarshalText(value []byte) error { _ = "STUB: not implemented"; return nil }

// CalnexAPI returns probe name (lower case)
func (p Probe) CalnexAPI() string { _ = "STUB: not implemented"; return "" }

// ServerType returns server type like "server_ip" or "master_ip"
func (p Probe) ServerType() string { _ = "STUB: not implemented"; return "" }

// CalnexName returns Calnex Name like "PTP slave" or "NTP client"
func (p Probe) CalnexName() string { _ = "STUB: not implemented"; return "" }

const (
	// measureURL is a base URL for to the measurement API
	measureURL = "https://%s/api/get/measure/%s"
	dataURL    = "https://%s/api/getdata?channel=%s&datatype=%s&reset=%t"

	startMeasure = "https://%s/api/startmeasurement"
	stopMeasure  = "https://%s/api/stopmeasurement"

	getSettingsURL      = "https://%s/api/getsettings"
	setSettingsURL      = "https://%s/api/setsettings"
	getStatusURL        = "https://%s/api/getstatus"
	getProblemReportURL = "https://%s/api/getproblemreport"

	clearDeviceURL = "https://%s/api/cleardevice?action=cleardevice"
	rebootURL      = "https://%s/api/reboot?action=reboot"

	versionURL       = "https://%s/api/version"
	uptimeURL        = "https://%s/api/uptime"
	systemMonitorURL = "https://%s/api/monitor/system"
	firmwareURL      = "https://%s/api/updatefirmware"
	certificateURL   = "https://%s/api/installcertificate"
	licenseURL       = "https://%s/api/option/load"

	gnssURL             = "https://%s/api/gnss/status"
	instrumentStatusURL = "https://%s/api/instrument/status"
	powerSupplyURL      = "https://%s/api/getpowersupplyinfo"
	rbURL               = "https://%s/api/rb/status"
)

var (
	// ErrBadChannel is returned when channel is not recognized
	ErrBadChannel = errors.New("channel is not recognized")
	errBadProbe   = errors.New("probe protocol is not recognized")
	errAPI        = errors.New("invalid response from API")
)

func parseResponse(response string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// NewAPI returns an pointer of API struct with default values.
func NewAPI(source string, insecureTLS bool, timeout time.Duration) *API {
	_ = "STUB: not implemented"
	return nil
}

// FetchCsv takes channel name (like 1, 2, c, d)
// it returns list of CSV lines which is []string
func (a *API) FetchCsv(channel Channel, allData bool) ([][]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check for empty response

// FetchChannelProbe returns monitored protocol of the channel
func (a *API) FetchChannelProbe(channel Channel) (*Probe, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FetchChannelTarget returns the measure target of the server monitored on the channel
func (a *API) FetchChannelTarget(channel Channel, probe Probe) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// FetchUsedChannels returns list of channels in use
func (a *API) FetchUsedChannels() ([]Channel, error) { _ = "STUB: not implemented"; return nil, nil }

// FetchSettings returns the calnex settings
func (a *API) FetchSettings() (*ini.File, error) { _ = "STUB: not implemented"; return nil, nil }

// FetchStatus returns the calnex status
func (a *API) FetchStatus() (*Status, error) { _ = "STUB: not implemented"; return nil, nil }

// FetchInstrumentStatus returns the calnex instrument status
func (a *API) FetchInstrumentStatus() (*InstrumentStatus, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FetchProblemReport saves a problem report
func (a *API) FetchProblemReport(dir string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// calnex_problem_report_2021-12-07_10-42-26.tar

// FetchVersion returns current Firmware Version
func (a *API) FetchVersion() (*Version, error) { _ = "STUB: not implemented"; return nil, nil }

// PushVersion uploads a new Firmware Version to the device
func (a *API) PushVersion(path string) (*Result, error) { _ = "STUB: not implemented"; return nil, nil }

// PushCert uploads a new Certificate to the device
func (a *API) PushCert(cert []byte) (*Result, error) { _ = "STUB: not implemented"; return nil, nil }

// PushLicense uploads a new license to the device
func (a *API) PushLicense(path string) (*Result, error) { _ = "STUB: not implemented"; return nil, nil }

// PushSettings pushes the calnex settings
func (a *API) PushSettings(f *ini.File) error { _ = "STUB: not implemented"; return nil }

func (a *API) postFile(url string, content *os.File) (*Result, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (a *API) post(url string, content *bytes.Buffer) (*Result, error) {
	_ = "STUB: not implemented"
	// content must be a bytes.Buffer or anything which supports .Len()
	// Otherwise Content-Length will not be set.
	return nil, nil
}

func (a *API) get(path string) error { _ = "STUB: not implemented"; return nil }

// StartMeasure starts measurement
func (a *API) StartMeasure() error { _ = "STUB: not implemented"; return nil }

// StopMeasure stops measurement
func (a *API) StopMeasure() error { _ = "STUB: not implemented"; return nil }

// ClearDevice clears device data
func (a *API) ClearDevice() error {
	_ = "STUB: not implemented"
	// check measurement status
	return nil
}

// stop measurement if possible

// Reboot the device
func (a *API) Reboot() error {
	_ = "STUB: not implemented"
	// check measurement status
	return nil
}

// stop measurement if possible

// GnssStatus returns current GNSS status
func (a *API) GnssStatus() (*GNSS, error) { _ = "STUB: not implemented"; return nil, nil }

// PowerSupplyStatus returns current PSU status
func (a *API) PowerSupplyStatus() (*PowerSupplyStatus, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FetchUptime returns uptime of the device
func (a *API) FetchUptime() (*Uptime, error) { _ = "STUB: not implemented"; return nil, nil }

// FetchSystemMonitor returns system monitor data
func (a *API) FetchSystemMonitor() (*SystemMonitor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// RBStatus returns current Rubidium clock status
func (a *API) RBStatus() (*RBStatus, error) { _ = "STUB: not implemented"; return nil, nil }
