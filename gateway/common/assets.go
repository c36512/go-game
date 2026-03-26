package common

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/spf13/viper"
)

const (
	assetsDefaultHost         = "http://127.0.0.1:7841"
	assetsDefaultChannel      = "dz"
	assetsDefaultCurrency     = "1"
	assetsReasonRedPacketSend = "red_packet_send"
	assetsRequestTimeout      = 5 * time.Second
)

var assetsTraceSeq uint64

type assetsBizTransferReq struct {
	Ch       string         `json:"ch"`
	Uid      string         `json:"uid"`
	Amount   int32          `json:"amount"`
	Reason   string         `json:"reason"`
	Currency string         `json:"currency"`
	Extra    map[string]any `json:"extra,omitempty"`
}

type assetsCommonResp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func SendRedPacket(fromUID, toUID int64, amount int32) error {
	if fromUID <= 0 {
		return errors.New("from_uid不能为空")
	}
	if toUID <= 0 {
		return errors.New("to_uid不能为空")
	}
	if amount <= 0 {
		return errors.New("amount必须大于0")
	}

	body := &assetsBizTransferReq{
		Ch:       assetsDefaultChannel,
		Uid:      fmt.Sprintf("%d", fromUID),
		Amount:   amount,
		Reason:   assetsReasonRedPacketSend,
		Currency: assetsDefaultCurrency,
		Extra: map[string]any{
			"to_uid": fmt.Sprintf("%d", toUID),
		},
	}

	return postBizTransfer(body)
}

func postBizTransfer(body *assetsBizTransferReq) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	signature, err := signAssetsPayload(payload)
	if err != nil {
		return err
	}

	url := strings.TrimRight(getAssetsHost(), "/") + "/api/biz_transfer"
	resp, err := PostJSON(context.Background(), url, payload, map[string]string{
		"TraceId":   genAssetsTraceID(),
		"Signature": signature,
	}, assetsRequestTimeout)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	rawBody := resp.Body
	if resp.StatusCode != 200 {
		return fmt.Errorf("http error:%d resp:%s", resp.StatusCode, string(rawBody))
	}
	if len(rawBody) == 0 {
		return errors.New("empty response body")
	}

	result := &assetsCommonResp{}
	if err := json.Unmarshal(rawBody, result); err != nil {
		return fmt.Errorf("json decode failed: %w resp:%s", err, string(rawBody))
	}
	if result.Code != 0 {
		if result.Msg != "" {
			return errors.New(result.Msg)
		}
		return fmt.Errorf("biz_transfer failed, code=%d", result.Code)
	}

	return nil
}

func getAssetsHost() string {
	host := firstNonEmpty(
		viper.GetString("assets.host"),
		os.Getenv("ASSETS_HOST"),
	)
	if host == "" {
		return assetsDefaultHost
	}
	return host
}

func genAssetsTraceID() string {
	seq := atomic.AddUint64(&assetsTraceSeq, 1) % 1000000
	return time.Now().Format("20060102150405") + fmt.Sprintf("%06d", seq)
}

func signAssetsPayload(payload []byte) (string, error) {
	key, err := loadAssetsPrivateKey()
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(payload)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func loadAssetsPrivateKey() (*rsa.PrivateKey, error) {
	pemData, err := getAssetsPrivateKeyPEM()
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, errors.New("invalid assets private key pem")
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	key, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("assets private key is not rsa")
	}
	return key, nil
}

func getAssetsPrivateKeyPEM() (string, error) {
	path := firstNonEmpty(
		viper.GetString("assets.private_key_path"),
		viper.GetString("assets.privateKeyPath"),
		os.Getenv("ASSETS_PRIVATE_KEY_PATH"),
	)
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	pemData := firstNonEmpty(
		viper.GetString("assets.private_key_pem"),
		viper.GetString("assets.privateKeyPem"),
		os.Getenv("ASSETS_PRIVATE_KEY_PEM"),
	)
	if pemData == "" {
		return "", errors.New("assets private key not configured")
	}

	// Support env values passed as a single line with escaped newlines.
	return strings.ReplaceAll(pemData, `\n`, "\n"), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
