package proton

import (
	"encoding/base64"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

type CalendarEvent struct {
	ID            string
	UID           string
	CalendarID    string
	SharedEventID string

	CreateTime    int64
	LastEditTime  int64
	StartTime     int64
	StartTimezone string
	EndTime       int64
	EndTimezone   string
	FullDay       Bool

	Author      string
	Permissions CalendarPermissions
	Attendees   []CalendarAttendee

	SharedKeyPacket   string
	CalendarKeyPacket string

	SharedEvents    []CalendarEventPart
	CalendarEvents  []CalendarEventPart
	AttendeesEvents []CalendarEventPart
	PersonalEvents  []CalendarEventPart
}

// TODO: Only personal events have MemberID; should we have a different type for that?
type CalendarEventPart struct {
	MemberID string

	Type      CalendarEventType
	Data      string
	Signature string
	Author    string
}

func (part CalendarEventPart) Decode(calKR *crypto.KeyRing, addrKR *crypto.KeyRing, kp []byte) error {
	if part.Type&CalendarEventTypeEncrypted != 0 {
		var enc *crypto.PGPMessage

		if kp != nil {
			raw, err := base64.StdEncoding.DecodeString(part.Data)
			if err != nil {
				return err
			}

			enc = crypto.NewPGPSplitMessage(kp, raw).GetPGPMessage()
		} else {
			var err error

			if enc, err = crypto.NewPGPMessageFromArmored(part.Data); err != nil {
				return err
			}
		}

		dec, err := calKR.Decrypt(enc, nil, crypto.GetUnixTime())
		if err != nil {
			return err
		}

		part.Data = dec.GetString()
	}

	if part.Type&CalendarEventTypeSigned != 0 {
		sig, err := crypto.NewPGPSignatureFromArmored(part.Signature)
		if err != nil {
			return err
		}

		if err := addrKR.VerifyDetached(crypto.NewPlainMessageFromString(part.Data), sig, crypto.GetUnixTime()); err != nil {
			return err
		}
	}

	return nil
}

func (part CalendarEventPart) Encode(calKR *crypto.KeyRing) error {
	// part.Data is probably wrong, should probably take a parameter to encode into part.Data
	// should probably check decoded data fetched from the API
	raw := base64.StdEncoding.EncodeToString([]byte(part.Data))

	if part.Type&CalendarEventTypeSigned != 0 {
		sig, err := calKR.SignDetached(crypto.NewPlainMessageFromString(raw))
		if err != nil {
			return err
		}

		if part.Signature, err = sig.GetArmored(); err != nil {
			return err
		}
	}

	if part.Type&CalendarEventTypeEncrypted != 0 {
		enc, err := calKR.Encrypt(crypto.NewPlainMessageFromString(raw), nil)
		if err != nil {
			return err
		}

		if part.Data, err = enc.GetArmored(); err != nil {
			return err
		}
	} else {
		part.Data = raw
	}

	return nil
}

type CalendarEventType int

const (
	CalendarEventTypeClear CalendarEventType = iota
	CalendarEventTypeEncrypted
	CalendarEventTypeSigned
)

type CalendarAttendee struct {
	ID          string
	Token       string
	Status      CalendarAttendeeStatus
	Permissions CalendarPermissions
}

// TODO: What is this?
type CalendarAttendeeStatus int

const (
	CalendarAttendeeStatusPending CalendarAttendeeStatus = iota
	CalendarAttendeeStatusMaybe
	CalendarAttendeeStatusNo
	CalendarAttendeeStatusYes
)

type (
	CreateCalendarEventReq struct {
		MemberId string
		Events   CreateCalendarEventReqEvents
	}
	CreateCalendarEventReqEvents struct {
		Overwrite int
		Events    CreateCalendarEventReqEvent
	}
	CreateCalendarEventReqEvent struct {
		// https://github.com/ProtonMail/proton-shared/blob/master/lib/interfaces/calendar/Api.ts#L66
		Permissions           CalendarPermissions
		IsOrganizer           int // 0 or 1
		IsPersonalSingleEdit  bool
		Notifications         []NotificationEvent // ?
		Color                 *string
		VideoConferencingData *string // ?
		SharedKeyPacket       *string
		SharedEventContent    []CalendarEventPart
		CalendarEventContent  []CalendarEventPart
		Attendees             []CalendarAttendee
	}
)

type CreateCalendarEventResp struct {
	APIError
	Index    int
	Response struct {
		Code  int
		Event CalendarEvent
	}
}
