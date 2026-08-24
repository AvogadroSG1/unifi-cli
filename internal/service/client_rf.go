package service

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/AvogadroSG1/unifi-cli/internal/domain"
)

// notApplicable renders a column that has no meaningful value for this client,
// such as any RF figure on a wired client. Blank beats a misleading zero.
const notApplicable = "-"

// RetryPct returns a client's TX retry percentage.
//
// The controller reports a retry percentage for radios but not for clients, so
// it is derived from the cumulative counters. Reported as not-ok when there is
// no traffic to divide by.
func RetryPct(txRetries, txPackets int64) (float64, bool) {
	if txPackets <= 0 {
		return 0, false
	}

	return float64(txRetries) / float64(txPackets) * 100, true
}

// ToClientListRows flattens clients into the RF view rendered by `clients list`,
// sorted worst-retry first so the problem devices surface at the top.
func ToClientListRows(clients []domain.Client) []domain.ClientListRow {
	rows := make([]domain.ClientListRow, 0, len(clients))

	for _, c := range clients {
		rows = append(rows, toClientListRow(c))
	}

	sort.SliceStable(rows, func(i, j int) bool {
		return retrySortKey(rows[i]) > retrySortKey(rows[j])
	})

	return rows
}

func toClientListRow(c domain.Client) domain.ClientListRow {
	row := domain.ClientListRow{
		Name:    displayName(c),
		MAC:     c.MAC,
		IP:      c.IP,
		AP:      notApplicable,
		Band:    notApplicable,
		Channel: notApplicable,
		Proto:   notApplicable,
		Signal:  notApplicable,
		SNR:     notApplicable,
		Retry:   notApplicable,
		TxRate:  notApplicable,
		Blocked: c.Blocked,

		ID:       c.ID,
		Hostname: c.Hostname,
		ESSID:    c.ESSID,
		IsWired:  c.IsWired,
		RxBytes:  c.RxBytes,
		TxBytes:  c.TxBytes,

		SignalDBm:    c.Signal,
		NoiseDBm:     c.Noise,
		ChannelNum:   c.Channel,
		Radio:        c.Radio,
		TxRateKbps:   c.TxRate,
		RxRateKbps:   c.RxRate,
		TxRetries:    c.TxRetries,
		TxPackets:    c.TxPackets,
		Satisfaction: c.Satisfaction,
	}

	if c.IsWired {
		row.Band = "wired"
		return row
	}

	row.AP = c.APMAC
	row.Band = BandLabel(c.Radio)
	row.Proto = c.RadioProto

	if c.Channel != 0 {
		row.Channel = strconv.Itoa(c.Channel)
	}

	if c.Signal != 0 {
		row.Signal = strconv.Itoa(c.Signal)

		// The controller reports signal and noise separately; SNR is the gap
		// between them and is what tells you whether a link is usable.
		if c.Noise != 0 {
			snr := c.Signal - c.Noise
			row.SNR = strconv.Itoa(snr)
			row.SNRDB = &snr
		}
	}

	if pct, ok := RetryPct(c.TxRetries, c.TxPackets); ok {
		row.Retry = fmt.Sprintf("%.1f", pct)
		row.RetryPct = &pct
	}

	if c.TxRate != 0 {
		row.TxRate = strconv.FormatInt(c.TxRate, 10)
	}

	return row
}

// displayName prefers the user-assigned name, falling back to the hostname and
// then the MAC, so a row is never anonymous.
func displayName(c domain.Client) string {
	if c.Name != "" {
		return c.Name
	}

	if c.Hostname != "" {
		return c.Hostname
	}

	return c.MAC
}

// retrySortKey orders rows by retry percentage, sinking rows that have no
// figure (wired clients, idle clients) below every measured one.
func retrySortKey(row domain.ClientListRow) float64 {
	pct, err := strconv.ParseFloat(row.Retry, 64)
	if err != nil {
		return -1
	}

	return pct
}
