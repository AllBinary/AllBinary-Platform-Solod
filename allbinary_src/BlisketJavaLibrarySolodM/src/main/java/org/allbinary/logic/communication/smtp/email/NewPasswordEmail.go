//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.communication.smtp.email
// jclass NewPasswordEmail extends Object
// jfield NewPasswordEmail logUtil commonStrings abeClientInformation userInterface newPassword
var NewPasswordEmail__sinit int64 = 0
func NewPasswordEmail__clinit() int64 {
	if (NewPasswordEmail__sinit != 0) {
		return 0
	}
	NewPasswordEmail__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func NewPasswordEmail__initFields(this int64) int64 {
	NewPasswordEmail__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	NewPasswordEmail__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewPasswordEmail__init_3(this int64, p_abeClientInformation int64, p_userInterface int64, p_newPassword int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	var l_newPassword int64 = p_newPassword
	_ = l_newPassword
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NewPasswordEmail__initFields(this)
	NewPasswordEmail__uset_abeClientInformation(this, l_abeClientInformation)
	NewPasswordEmail__uset_userInterface(this, l_userInterface)
	NewPasswordEmail__uset_newPassword(this, l_newPassword)
	return 0
	return 0
}
func NewPasswordEmail__new_3(p_abeClientInformation int64, p_userInterface int64, p_newPassword int64) int64 {
	NewPasswordEmail__clinit()
	var this int64 = jnew(jcid_NewPasswordEmail, jsize_NewPasswordEmail)
	_ = this
	NewPasswordEmail__init_3(this, p_abeClientInformation, p_userInterface, p_newPassword)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewPasswordEmail__m_process_0(this int64) int64 {
	jm_notifyStoreAdmin_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_notifyUser_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewPasswordEmail__m_notifyStoreAdmin_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NewPasswordEmail__uget_logUtil(this), jr_literal(&jls_bdff3f342975, "notifyStoreAdmin"), this, jr_literal(&jls_bdff3f342975, "notifyStoreAdmin"))
			if (jexc != 0) {
				break
			}
		}
		var l_emailSubject int64 = jr_concat(jr_literal(&jls_43aa2099d0cd, "New Password For User: "), jm_getUserName_0(NewPasswordEmail__uget_userInterface(this)))
		_ = l_emailSubject
		if (jexc != 0) {
			break
		}
		var l_emailBody int64 = jr_concat(jr_literal(&jls_7c9fb76ee778, "New Password: "), NewPasswordEmail__uget_newPassword(this))
		_ = l_emailBody
		var l_basicEmailInfo int64 = AdminEmailInfo__new_2(l_emailSubject, l_emailBody)
		_ = l_basicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_emailInfo int64 = EmailInfo__new_1(l_basicEmailInfo)
		_ = l_emailInfo
		if (jexc != 0) {
			break
		}
		var l_adminUserEmailEventHandler int64 = jm_getInstance_2__hOU(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), NewPasswordEmail__uget_abeClientInformation(this), UserEmailEventNameData__sget_NEWPASSWORD())
		_ = l_adminUserEmailEventHandler
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hUO(l_adminUserEmailEventHandler, UserEmailEventNameData__sget_NEWPASSWORD(), l_emailInfo)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(NewPasswordEmail__uget_logUtil(this), jgetf_EXCEPTION(NewPasswordEmail__uget_commonStrings(this)), this, jr_literal(&jls_4a1f399867e6, "emailAdmin"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewPasswordEmail__m_notifyUser_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NewPasswordEmail__uget_logUtil(this), jr_literal(&jls_abc6b40e87d1, "Email User"), this, jr_literal(&jls_91fc216dfe28, "notifyUser()"))
			if (jexc != 0) {
				break
			}
		}
		var l_subject int64 = jr_literal(&jls_dc42a3a1b732, "New Password")
		_ = l_subject
		var l_body int64 = jr_concat(jr_literal(&jls_7c9fb76ee778, "New Password: "), NewPasswordEmail__uget_newPassword(this))
		_ = l_body
		var l_basicEmailInfo int64 = AdminEmailInfo__new_2(l_subject, l_body)
		_ = l_basicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_emailInfo int64 = EmailInfo__new_1(l_basicEmailInfo)
		_ = l_emailInfo
		if (jexc != 0) {
			break
		}
		var l_userEmailEventHandler int64 = jm_getInstance_3__hOUO(UserEmailEventHandlerSingletons__s_getInstance_0(), NewPasswordEmail__uget_abeClientInformation(this), UserEmailEventNameData__sget_NEWPASSWORD(), NewPasswordEmail__uget_userInterface(this))
		_ = l_userEmailEventHandler
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hUO(l_userEmailEventHandler, UserEmailEventNameData__sget_NEWPASSWORD(), l_emailInfo)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(NewPasswordEmail__uget_logUtil(this), jgetf_EXCEPTION(NewPasswordEmail__uget_commonStrings(this)), this, jr_literal(&jls_9aaec752ad58, "notifyUser"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_bdff3f342975 int64 = 0
var jls_43aa2099d0cd int64 = 0
var jls_7c9fb76ee778 int64 = 0
var jls_4a1f399867e6 int64 = 0
var jls_abc6b40e87d1 int64 = 0
var jls_91fc216dfe28 int64 = 0
var jls_dc42a3a1b732 int64 = 0
var jls_9aaec752ad58 int64 = 0

