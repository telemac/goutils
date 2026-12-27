package shell

import (
	"context"
	"errors"
	"os/exec"
	"time"

	"github.com/cloudevents/sdk-go/v2/event"
	"github.com/cloudevents/sdk-go/v2/types"
	"github.com/sirupsen/logrus"
	"github.com/telemac/goutils/natsevents"
	"github.com/telemac/goutils/natsservice"
	"github.com/telemac/goutils/net"
)

const maxCommandTimeout = 5 * time.Minute

type ShellCommandParams struct {
	Command  []string `json:"command"`
	Response string   `json:"response,omitempty"`
	Error    error    `json:"error,omitempty"`
}

type ShellService struct {
	natsservice.NatsService
}

func commandTimeout(request *event.Event) (time.Duration, error) {
	value, ok := request.Extensions()["timeout"]
	if !ok {
		return maxCommandTimeout, nil
	}
	seconds, err := types.ToInteger(value)
	if err != nil || seconds <= 0 {
		return 0, errors.New("timeout must be a positive integer in seconds")
	}
	return min(time.Duration(seconds)*time.Second, maxCommandTimeout), nil
}

func (svc *ShellService) eventHandler(topic string, receivedEvent *event.Event, payload []byte, err error) (*event.Event, error) {
	// check if no error on cloud event formatting
	if err != nil {
		svc.Logger().WithFields(logrus.Fields{
			"topic":   topic,
			"event":   receivedEvent,
			"payload": string(payload),
			"error":   err,
		}).Error("receive cloud event")
		return nil, err
	}

	switch receivedEvent.Type() {
	case "com.plugis.shell.command":
		var params ShellCommandParams
		err = receivedEvent.DataAs(&params)
		if err != nil {
			svc.Logger().WithError(err).Warn("decode ShellCommandParams")
			return nil, err
		}

		if len(params.Command) < 1 {
			err = errors.New("command needs at least one parameter")
			svc.Logger().WithError(err).Warn("bad command parameters")
			return nil, err
		}
		timeout, err := commandTimeout(receivedEvent)
		if err != nil {
			return nil, err
		}

		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, params.Command[0], params.Command[1:]...)
		// A descendant can keep the output pipes open after the command exits.
		cmd.WaitDelay = time.Second
		out, err := cmd.CombinedOutput()
		if err != nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		params.Response, params.Error = string(out), err

		svc.Logger().WithField("out", string(params.Response)).Debug("command output")

		responseEvent := natsevents.NewEvent("", "com.plugis.shell.response", params)
		responseEvent.SetExtension("responsefor", receivedEvent.ID())
		responseEvent.SetSource("com.plugis.shell")

		return responseEvent, err

	default:
		svc.Logger().WithFields(logrus.Fields{
			"topic": topic,
			"type":  receivedEvent.Type(),
			"event": receivedEvent,
		}).Warn("unknown event type")
	}

	return nil, errors.New("unattainable code")
}

func (svc ShellService) Run(ctx context.Context, params ...interface{}) error {
	log := svc.Logger()

	log.Debug("ShellService started")
	defer log.Debug("ShellService ended")

	var err error

	// register eventHandler for event reception
	mac, err := net.GetMACAddress()
	if err != nil {
		svc.Logger().WithError(err).Error("get mac accress")
	}
	topic := "com.plugis.shell." + mac
	err = svc.Transport().RegisterHandler(svc.eventHandler, topic)
	if err != nil {
		svc.Logger().WithError(err).Error("register event handler")
		return err
	}

	<-ctx.Done()

	return nil
}
