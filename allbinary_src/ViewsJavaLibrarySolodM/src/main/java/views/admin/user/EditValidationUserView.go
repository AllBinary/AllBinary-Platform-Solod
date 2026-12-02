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
// jpackage views.admin.user
// jclass EditValidationUserView extends UserView implements ValidationComponentInterface
// jfield EditValidationUserView logUtil userName
var EditValidationUserView__sinit int64 = 0
func EditValidationUserView__clinit() int64 {
	if (EditValidationUserView__sinit != 0) {
		return 0
	}
	EditValidationUserView__sinit = 1
	UserView__clinit()
	return 0
	return 0
}
func EditValidationUserView__initFields(this int64) int64 {
	EditValidationUserView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationUserView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	UserView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	EditValidationUserView__initFields(this)
	var l_httpServletRequest int64 = jm_getRequest_0(jm_getPageContext_0(this))
	_ = l_httpServletRequest
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_toHashMap_0(RequestParams__new_1(l_httpServletRequest))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	EditValidationUserView__uset_userName(this, jm_get_0(UserName__new_1(l_hashMap)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationUserView__new_1(p_transformInfoInterface int64) int64 {
	EditValidationUserView__clinit()
	var this int64 = jnew(jcid_EditValidationUserView, jsize_EditValidationUserView)
	_ = this
	EditValidationUserView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EditValidationUserView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jm_isValid_1__hS(UserName__s_getInstance_0(), EditValidationUserView__uget_userName(this)) == 1))) {
			EditValidationUserView__uset_user(this, jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), EditValidationUserView__uget_userName(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((EditValidationUserView__uget_user(this) == 0))) {
				return 0
			}
		} else {
			return 0
		}
		return jm_isValid_0(EditValidationUserView__uget_user(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(EditValidationUserView__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(EditValidationUserView__uget_commonStrings(this)), l_e)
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
func EditValidationUserView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_1__hS(UserName__s_getInstance_0(), EditValidationUserView__uget_userName(this)) == 1))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationUserView__uget_logUtil(this), jr_literal(&jls_6db30096a54d, "User Name is valid"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			EditValidationUserView__uset_user(this, jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), EditValidationUserView__uget_userName(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((EditValidationUserView__uget_user(this) == 0))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3db8d5e2dc2f, "User does not exist.<br />"))
				if (jexc != 0) {
					break
				}
				return jm_toString_0(l_stringBuffer)
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7b910302a9e1, "User Name is not valid.<br />"))
			if (jexc != 0) {
				break
			}
			return jm_toString_0(l_stringBuffer)
		}
		if jt(jb((jm_isValid_0(EditValidationUserView__uget_user(this)) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(EditValidationUserView__uget_logUtil(this), jr_literal(&jls_280b38180fdc, "User exists but is invalid - Probably manually modified"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4a15f8eb9485, "User data is not valid - Please call administrator.<br />"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(EditValidationUserView__uget_user(this)))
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
			jm_put_4__hSOSU(EditValidationUserView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EditValidationUserView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func EditValidationUserView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func EditValidationUserView__m_getTransformInfoInterface_0(this int64) int64 {
	return UserView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_6db30096a54d int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_3db8d5e2dc2f int64 = 0
var jls_7b910302a9e1 int64 = 0
var jls_280b38180fdc int64 = 0
var jls_4a15f8eb9485 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_fe2bbede6208 int64 = 0

