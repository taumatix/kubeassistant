package hagobroker

import (
	"context"
	"log/slog"
	"net/url"
	"time"
)

// DialReaderForTest opens the read connection alone, so a test can tell its
// authentication apart from the publishing connection's. The returned func
// closes it.
func DialReaderForTest(ctx context.Context, within time.Duration, opts Options) (func(), error) {
	broker, err := url.Parse(opts.BrokerURL)
	if err != nil {
		return nil, err
	}
	dialing, cancel := context.WithTimeout(ctx, within)
	defer cancel()
	r, err := dialReader(dialing, broker, opts.ClientID+ReaderSuffix, opts.Credentials, slog.New(slog.DiscardHandler))
	if err != nil {
		return nil, err
	}
	return func() {
		closing, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = r.close(closing)
	}, nil
}
