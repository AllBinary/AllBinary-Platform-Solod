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
// jclass UpdateValidationUserView extends HttpStoreComponentView implements ValidationComponentInterface
// jfield UpdateValidationUserView logUtil user
var UpdateValidationUserView__sinit int64 = 0
func UpdateValidationUserView__clinit() int64 {
	if (UpdateValidationUserView__sinit != 0) {
		return 0
	}
	UpdateValidationUserView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func UpdateValidationUserView__initFields(this int64) int64 {
	UpdateValidationUserView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UpdateValidationUserView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	UpdateValidationUserView__initFields(this)
	UpdateValidationUserView__uset_user(this, NewUserFactory__s_getInstance_1__hO(l_transformInfoInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UpdateValidationUserView__new_1(p_transformInfoInterface int64) int64 {
	UpdateValidationUserView__clinit()
	var this int64 = jnew(jcid_UpdateValidationUserView, jsize_UpdateValidationUserView)
	_ = this
	UpdateValidationUserView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UpdateValidationUserView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(UpdateValidationUserView__uget_user(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UpdateValidationUserView__uget_logUtil(this), jr_literal(&jls_09e0af6ac383, "User does not exist"), this, jgetf_IS_VALID(UpdateValidationUserView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jb((jm_isValid_0(UpdateValidationUserView__uget_user(this)) == 0))) {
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
			jm_put_4__hSOSU(UpdateValidationUserView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(UpdateValidationUserView__uget_commonStrings(this)), l_e)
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
func UpdateValidationUserView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(UpdateValidationUserView__uget_user(this))) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UpdateValidationUserView__uget_logUtil(this), jr_literal(&jls_09e0af6ac383, "User does not exist"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"))
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bcdc6226400f, "Unable to update user that does not exist.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_isValid_0(UpdateValidationUserView__uget_user(this)) == 0))) {
			jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(UpdateValidationUserView__uget_user(this)))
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
			jm_put_4__hSOSU(UpdateValidationUserView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func UpdateValidationUserView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func UpdateValidationUserView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func UpdateValidationUserView__m_view_0(this int64) int64 {
	return jm_view_1__hO(ValidationOnlyTempUtil__s_getInstance_0(), this)
	return 0
	return 0
}
func UpdateValidationUserView__m_getTransformInfoInterface_0(this int64) int64 {
	return HttpStoreComponentView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_09e0af6ac383 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_bcdc6226400f int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_cdc5e5a235ba int64 = 0

