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
// jclass UsersValidationView extends UsersView implements ValidationComponentInterface
// jfield UsersValidationView logUtil
var UsersValidationView__sinit int64 = 0
func UsersValidationView__clinit() int64 {
	if (UsersValidationView__sinit != 0) {
		return 0
	}
	UsersValidationView__sinit = 1
	UsersView__clinit()
	return 0
	return 0
}
func UsersValidationView__initFields(this int64) int64 {
	UsersValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UsersValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	UsersView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	UsersValidationView__initFields(this)
	var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
	_ = l_httpTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	var l_role int64 = jm_get_1__hS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_toString_0(UserRoleData__sget_NAME()))
	_ = l_role
	if (jexc != 0) {
		return 0
	}
	var l_userRole int64 = UserRoleB__s_getRole_1__hS(l_role)
	_ = l_userRole
	if (jexc != 0) {
		return 0
	}
	UsersValidationView__uset_userVector(this, jm_getUsersWithRole_1__hO(UserEntityFactory__s_getInstance_0(), l_userRole))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UsersValidationView__new_1(p_transformInfoInterface int64) int64 {
	UsersValidationView__clinit()
	var this int64 = jnew(jcid_UsersValidationView, jsize_UsersValidationView)
	_ = this
	UsersValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UsersValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jm_size_0(UsersValidationView__uget_userVector(this)) > 0))) {
			return 1
		} else {
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UsersValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(UsersValidationView__uget_commonStrings(this)), l_e)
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
func UsersValidationView__m_validationInfo_0(this int64) int64 {
	for {
		return jr_literal(&jls_57d5ec1e6da2, "No Users")
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UsersValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func UsersValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func UsersValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func UsersValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return UsersView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_bc0fab22a556 int64 = 0
var jls_57d5ec1e6da2 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

