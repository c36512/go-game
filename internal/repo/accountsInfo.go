package repo

import (
	"errors"

	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"gorm.io/gorm"
)

// AccountsInfoRepo
type AccountsInfoRepo struct {
	DB *gorm.DB
}

func NewAccountsInfoRepo(db *gorm.DB) *AccountsInfoRepo {
	return &AccountsInfoRepo{DB: db}
}

// Create 插入数据
func (a *AccountsInfoRepo) Create(entity *model.AccountsInfo) error {
	return a.DB.Create(entity).Error
}

// GetByID 根据 ID 获取数据
func (a *AccountsInfoRepo) GetByID(id interface{}) (*model.AccountsInfo, error) {
	var entity model.AccountsInfo
	if err := a.DB.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// GetByAccounts 根据 accounts 获取数据
func (a *AccountsInfoRepo) GetByAccounts(accounts string) (*model.AccountsInfo, error) {
	var entity model.AccountsInfo
	if err := a.DB.Where("Accounts = ?", accounts).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// GetAll 获取所有数据
func (a *AccountsInfoRepo) GetAll() ([]*model.AccountsInfo, error) {
	var entities []*model.AccountsInfo
	if err := a.DB.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// Update 更新数据
func (a *AccountsInfoRepo) Update(entity *AccountsInfoRepo) error {
	return a.DB.Save(entity).Error
}

// DeleteByID 根据 ID 删除数据
func (a *AccountsInfoRepo) DeleteByID(id interface{}) error {
	return a.DB.Delete(new(AccountsInfoRepo), id).Error
}

// --- 存储过程调用 (对应 LogonLink.lua) ---
/**
 * CallLogon_Accounts_new 对应登录存储过程
 * 参数根据 Lua 逻辑：账号, 密码, 账号类型, 渠道, 机器码, IP, 位置, 令牌用户ID, 登录位置, 版本, 服务器版本, 设备型号, 系统版本, 真实IP
 */
func (a *AccountsInfoRepo) CallLogon_Accounts_new(params *model.LogonAccountsNewParams) (*model.LogonResult, error) {
	var result model.LogonResult

	// 在 MySQL 中调用存储过程使用 CALL 关键字
	// 注意：参数顺序必须与数据库中定义的存储过程完全一致
	// 使用 Scan() 让 GORM 自动处理字段映射
	err := a.DB.Raw("CALL Logon_Accounts_new(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		params.Accounts,
		params.Password,
		params.AccountType,
		params.Channel,
		params.Models,
		params.IP,
		params.Location,
		params.TokenUserId,
		params.LogonPos,
		params.Versions,
		params.ServerVersion,
		params.DeviceModel,
		params.SysVersion,
		params.RealIp,
	).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

/**
 * CallRegist_Accounts 对应注册存储过程
 * 对应 Lua 中的 OnRegist_Module 逻辑
 * 参数顺序根据 Lua 实现：账号, 密码, 账号类型, 昵称, 头像ID, 性别, 渠道, IP, 平台, 版本, 推荐码, 店铺ID, Telegram用户ID, 预留参数, Telegram用户名(Base64编码)
 */
func (a *AccountsInfoRepo) CallRegist_Accounts(params *model.RegistAccountsParams) (*model.RegistResult, error) {
	var result model.RegistResult

	// 使用 Scan() 让 GORM 自动处理字段映射
	err := a.DB.Raw("CALL Regist_Accounts(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		params.Accounts,
		params.Password,
		params.AccountType,
		params.NickName,
		params.FaceID,
		params.Sex,
		params.Channel,
		params.IP,
		params.Platform,
		params.Versions,
		params.InviteCode,
		params.ShopID,
		params.TgUid,
		params.Reserved,
		params.TgUserNameBase64,
	).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (a *AccountsInfoRepo) ResetPwd(params *pb.PasswordResetReq) error {
	return a.DB.Transaction(func(tx *gorm.DB) error {
		var res *gorm.DB

		switch params.GetNWay() {
		case 6:
			// 邮箱
			res = tx.Model(&model.AccountsInfo{}).
				Where("mail = ?", params.SAddrNew).
				Update("password", params.GetSPasswordNew())

		case 5:
			// 手机号
			res = tx.Model(&model.AccountsInfo{}).
				Where("bin_ding_phone = ?", params.SAddrNew).
				Update("password", params.GetSPasswordNew())

		default:
			return errors.New("invalid nWay")
		}

		if res.Error != nil {
			return res.Error
		}

		return nil
	})
}

func (a *AccountsInfoRepo) GetBindAddr(accounts string) (*model.BindAddrResult, error) {
	var row model.BindAddrResult

	err := a.DB.
		Raw("CALL GetBindAddr(?)", accounts).
		Scan(&row).Error

	if err != nil {
		return nil, err
	}

	return &row, nil
}
