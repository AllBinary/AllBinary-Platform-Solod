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
// jpackage org.allbinary.business.user.username
// jclass UserName extends Object
// jfield UserName logUtil userName
var UserName__sinit int64 = 0
var UserName__sv_instance int64 = 0
func UserName__sget_instance() int64 {
	UserName__clinit()
	return UserName__sv_instance
	return 0
}
func UserName__sset_instance(v int64) int64 {
	UserName__clinit()
	UserName__sv_instance = v
	return v
	return 0
}
func UserName__clinit() int64 {
	if (UserName__sinit != 0) {
		return 0
	}
	UserName__sinit = 1
	Object__clinit()
	UserName__sv_instance = UserName__new_0()
	return 0
	return 0
}
func UserName__initFields(this int64) int64 {
	UserName__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserName__s_getInstance_0() int64 {
	UserName__clinit()
	return UserName__sget_instance()
	return 0
	return 0
}
func UserName__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserName__initFields(this)
	return 0
	return 0
}
func UserName__new_0() int64 {
	UserName__clinit()
	var this int64 = jnew(jcid_UserName, jsize_UserName)
	_ = this
	UserName__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserName__init_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserName__initFields(this)
	UserName__uset_userName(this, jm_get_1__hS(l_hashMap, UserData__sget_USERNAME()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserName__new_1(p_hashMap int64) int64 {
	UserName__clinit()
	var this int64 = jnew(jcid_UserName, jsize_UserName)
	_ = this
	UserName__init_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserName__m_isValid_0(this int64) int64 {
	for {
		return jm_isValid_1__hS(this, UserName__uget_userName(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserName__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jr_literal(&jls_e1f6e406971a, "isUserNameValid()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserName__m_get_0(this int64) int64 {
	return UserName__uget_userName(this)
	return 0
	return 0
}
func UserName__m_isValid_1__pS(this int64, p_aUserName int64) int64 {
	var l_aUserName int64 = p_aUserName
	_ = l_aUserName
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
		_ = l_booleanFactory
		if (jexc != 0) {
			break
		}
		var l_valid int64 = jgetf_TRUE(l_booleanFactory)
		_ = l_valid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VALIDATION(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserName__uget_logUtil(this), jr_concat(jr_literal(&jls_5df3785c10b2, "UserName: "), l_aUserName), this, jgetf_IS_VALID(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_aUserName, 5, UserData__sget_MAXLEN()))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VALIDATION(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UserName__uget_logUtil(this), jr_literal(&jls_bb157c989fa9, "UserName is invalid"), this, jgetf_IS_VALID(l_commonStrings))
				if (jexc != 0) {
					break
				}
			}
			l_valid = jgetf_FALSE(l_booleanFactory)
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserName__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserName__s_getValidationInfo_1__pS(p_aUserName int64) int64 {
	UserName__clinit()
	var l_aUserName int64 = p_aUserName
	_ = l_aUserName
	if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), l_aUserName, 5, UserData__sget_MAXLEN()))) {
		return jr_literal(&jls_81ff89a4186c, "Please enter a User Name with more than 5 characters.<br/>")
	}
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_e1f6e406971a int64 = 0
var jls_5df3785c10b2 int64 = 0
var jls_bb157c989fa9 int64 = 0
var jls_81ff89a4186c int64 = 0

