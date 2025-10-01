package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
)

func main() {
	log.SetFlags(0)
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	creds, err := cfg.Credentials.Retrieve(ctx)
	if err != nil {
		return err
	}
	u := &url.URL{Scheme: "https", Host: "bedrock.amazonaws.com", Path: "/"}
	q := make(url.Values)
	q.Set("Action", "CallWithBearerToken")
	q.Set("X-Amz-Expires", strconv.FormatInt(int64((12*time.Hour).Seconds()), 10))
	u.RawQuery = q.Encode()
	r, err := http.NewRequest(http.MethodPost, u.String(), nil)
	if err != nil {
		return err
	}
	r.Header.Set("Host", "bedrock.amazonaws.com")
	empty := sha256.Sum256(nil)
	payloadHash := hex.EncodeToString(empty[:])

	signedURL, _, err := v4.NewSigner().PresignHTTP(ctx, creds, r, payloadHash, "bedrock", cfg.Region, time.Now())
	if err != nil {
		return err
	}
	raw := strings.TrimPrefix(signedURL, "https://") + "&Version=1"
	token := "bedrock-api-key-" + base64.StdEncoding.EncodeToString([]byte(raw))
	fmt.Println(token)
	return nil
}
