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
// jpackage views.generic.user
// jclass EditValidationView extends UserView implements ValidationComponentInterface
// jfield EditValidationView logUtil
var EditValidationView__sinit int64 = 0
func EditValidationView__clinit() int64 {
	if (EditValidationView__sinit != 0) {
		return 0
	}
	EditValidationView__sinit = 1
	UserView__clinit()
	return 0
	return 0
}
func EditValidationView__initFields(this int64) int64 {
	EditValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	UserView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	EditValidationView__initFields(this)
	return 0
	return 0
}
func EditValidationView__new_1(p_transformInfoInterface int64) int64 {
	EditValidationView__clinit()
	var this int64 = jnew(jcid_EditValidationView, jsize_EditValidationView)
	_ = this
	EditValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EditValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jm_isValid_1__hS(UserName__s_getInstance_0(), jm_getUserName_0(jm_getWeblisketSession_0(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_9ce4e06e5cfb, "Failed to validate username"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		EditValidationView__uset_user(this, jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(jm_getWeblisketSession_0(this))))
		if (jexc != 0) {
			break
		}
		if jt(jb((EditValidationView__uget_user(this) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_09e0af6ac383, "User does not exist"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jb((jm_isValid_0(EditValidationView__uget_user(this)) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_280b38180fdc, "User exists but is invalid - Probably manually modified"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(EditValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)), l_e)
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
func EditValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_1__hS(UserName__s_getInstance_0(), jm_getUserName_0(jm_getWeblisketSession_0(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_9ce4e06e5cfb, "Failed to validate username"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_202ea9e179c5, "Session User Name is not valid - Your session data has been logged!"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((EditValidationView__uget_user(this) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_09e0af6ac383, "User does not exist"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f52998c65dd8, "User profile does not exist - Your session data has been logged!"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_isValid_0(EditValidationView__uget_user(this)) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationView__uget_logUtil(this), jr_literal(&jls_280b38180fdc, "User exists but is invalid - Probably manually modified"), this, jgetf_IS_VALID(EditValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(EditValidationView__uget_user(this)))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(EditValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func EditValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func EditValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return UserView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_9ce4e06e5cfb int64 = 0
var jls_09e0af6ac383 int64 = 0
var jls_280b38180fdc int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_202ea9e179c5 int64 = 0
var jls_f52998c65dd8 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_cdc5e5a235ba int64 = 0

