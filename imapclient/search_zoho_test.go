package imapclient

import (
	"bufio"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/internal/imapwire"
)

// Zoho answers a CONDSTORE UID SEARCH that matches nothing with two SPs
// before the mod-sequence: "* SEARCH  (MODSEQ 123)". Rejecting it failed
// every sync of the folder (godwit-email/godwit#1178).
func TestHandleSearchExtraSPs(t *testing.T) {
	for _, tc := range []struct {
		name, in   string
		wantUIDs   []imap.UID
		wantModSeq uint64
	}{
		{"zoho empty", "  (MODSEQ 1797630586566010800)", nil, 1797630586566010800},
		{"double SP between numbers", " 3  5 (MODSEQ 9)", []imap.UID{3, 5}, 9},
		{"plain", " 3 5", []imap.UID{3, 5}, 0},
		{"empty", "", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dec := imapwire.NewDecoder(bufio.NewReader(strings.NewReader(tc.in+"\r\n")), imapwire.ConnSideClient)
			cmd := &SearchCommand{data: imap.SearchData{All: imap.UIDSet{}}}
			c := &Client{dec: dec, pendingCmds: []command{cmd}}
			if err := c.handleSearch(); err != nil {
				t.Fatalf("handleSearch() = %v", err)
			}
			if !dec.ExpectCRLF() {
				t.Fatalf("not at the line's end: %v", dec.Err())
			}
			uids, _ := cmd.data.All.(imap.UIDSet).Nums()
			if len(uids) != len(tc.wantUIDs) {
				t.Fatalf("UIDs = %v, want %v", uids, tc.wantUIDs)
			}
			for i := range uids {
				if uids[i] != tc.wantUIDs[i] {
					t.Fatalf("UIDs = %v, want %v", uids, tc.wantUIDs)
				}
			}
			if cmd.data.ModSeq != tc.wantModSeq {
				t.Errorf("ModSeq = %d, want %d", cmd.data.ModSeq, tc.wantModSeq)
			}
		})
	}
}
