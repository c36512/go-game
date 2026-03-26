package login

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"regexp"
	"time"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/redis"
	"github.com/liangdas/mqantserver/server/login/constant"
)

var (
	phoneReg = regexp.MustCompile(`^(\d{1,4})-(\d{6,14})$`)

	mailReg = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
)

type VerifyCodeHelper struct {
	Addr    string             // 手机号或邮箱
	Way     int                // 1: 手机, 2: 邮箱
	Purpose int                // 用途
	Redis   *redis.RedisClient // Redis 句柄
}

func NewVerifyCodeHelper(addr string, way int, purpose int, rdb *redis.RedisClient) *VerifyCodeHelper {
	return &VerifyCodeHelper{
		Addr:    addr,
		Way:     way,
		Purpose: purpose,
		Redis:   rdb,
	}
}

func (v *VerifyCodeHelper) SendCode(ctx context.Context) (int32, error) {
	if err := v.checkParams(); err != nil {
		return 0, err
	}

	code := int32(rand.Intn(900000) + 100000)

	if err := v.dispatchSend(ctx, code); err != nil {
		return 0, err
	}

	key := v.redisKey()
	ttl := v.ttlSeconds()

	if err := v.Redis.Set(ctx, key, code, time.Duration(ttl)*time.Second); err != nil {
		return 0, err
	}

	return code, nil
}

func (v *VerifyCodeHelper) VerifyCode(ctx context.Context, verifyCode string) error {
	if verifyCode == "" {
		return errors.New("verify code empty")
	}

	key := v.redisKey()

	val, err := v.Redis.Get(ctx, key)
	if err != nil {
		return err
	}

	if val != verifyCode {
		return errors.New("invalid verify code")
	}

	_ = v.Redis.Del(ctx, key)
	return nil
}

func (v *VerifyCodeHelper) checkParams() (err error) {
	if v.Addr == "" {
		return errors.New("invalid addr")
	}

	switch v.Way {
	case constant.LogonVerifyCodeWayPhone:
		if !phoneReg.MatchString(v.Addr) {
			return errors.New("invalid phone number")
		}
	case constant.LogonVerifyCodeWayMail:
		if !mailReg.MatchString(v.Addr) {
			return errors.New("invalid email address")
		}
	default:
		return fmt.Errorf("invalid way")
	}

	switch v.Purpose {
	case constant.LogonVerifyPurposeRegisterBind,
		constant.LogonVerifyPurposeResetPwd,
		constant.LogonVerifyPurposeModifyPayPwd:
	default:
		return errors.New("invalid purpose")
	}

	return nil
}

func (v *VerifyCodeHelper) dispatchSend(ctx context.Context, code int32) error {
	switch v.Way {
	case constant.LogonVerifyCodeWayPhone:
		return v.sendPhone(ctx, code)
	case constant.LogonVerifyCodeWayMail:
		return v.sendEmail(ctx, code)
	default:
		return fmt.Errorf("invalid send way")
	}
}

func (v *VerifyCodeHelper) redisKey() string {
	switch v.Way {
	case constant.LogonVerifyCodeWayPhone:
		return fmt.Sprintf(
			constant.LogonVerifyCodePhone,
			v.Purpose,
			v.Addr,
		)

	case constant.LogonVerifyCodeWayMail:
		return fmt.Sprintf(
			constant.LogonVerifyCodeMail,
			v.Purpose,
			v.Addr,
		)

	default:
		return ""
	}
}

func (v *VerifyCodeHelper) ttlSeconds() int {
	switch v.Way {
	case constant.LogonVerifyCodeWayPhone:
		return 90
	case constant.LogonVerifyCodeWayMail:
		return 300
	default:
		return 0
	}
}

func (v *VerifyCodeHelper) sendPhone(ctx context.Context, code int32) error {
	matches := phoneReg.FindStringSubmatch(v.Addr)
	if len(matches) != 3 {
		return errors.New("invalid phone format")
	}

	countryCode := matches[1]
	phone := matches[2]

	// URL 写死（国内 / 国外）
	var urlFmt string
	if countryCode == "86" {
		urlFmt = "http://mjadmin.qygaming.com/Auth/SendSMS?PhoneNumber=%s&Code=%d&CountryCode=%s"
	} else {
		urlFmt = "http://mjadmin.qygaming.com/Auth/SendSMS?PhoneNumber=%s&Code=%d&CountryCode=%s"
	}

	url := fmt.Sprintf(urlFmt, phone, code, countryCode)

	go func() {
		resp, err := http.Get(url)
		if err != nil {
			logger.ErrorfCtx(ctx, "sendPhone failed: %v url=%s", err, url)
			return
		}
		defer resp.Body.Close()
	}()

	return nil
}

func (v *VerifyCodeHelper) sendEmail(ctx context.Context, code int32) error {
	// URL 写死
	urlFmt := "http://127.0.0.1:8888/api/IMServer/SendMail?address=%s&code=%d"
	url := fmt.Sprintf(urlFmt, v.Addr, code)

	go func() {
		resp, err := http.Get(url)
		if err != nil {
			logger.ErrorfCtx(ctx, "sendEmail failed: %v url=%s", err, url)
			return
		}
		defer resp.Body.Close()
	}()

	return nil
}
