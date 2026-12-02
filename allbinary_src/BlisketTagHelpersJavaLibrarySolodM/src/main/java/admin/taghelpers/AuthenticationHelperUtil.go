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
// jpackage admin.taghelpers
// jclass AuthenticationHelperUtil extends Object
// jfield AuthenticationHelperUtil logUtil
var AuthenticationHelperUtil__sinit int64 = 0
var AuthenticationHelperUtil__sv_instance int64 = 0
func AuthenticationHelperUtil__sget_instance() int64 {
	AuthenticationHelperUtil__clinit()
	return AuthenticationHelperUtil__sv_instance
	return 0
}
func AuthenticationHelperUtil__sset_instance(v int64) int64 {
	AuthenticationHelperUtil__clinit()
	AuthenticationHelperUtil__sv_instance = v
	return v
	return 0
}
func AuthenticationHelperUtil__clinit() int64 {
	if (AuthenticationHelperUtil__sinit != 0) {
		return 0
	}
	AuthenticationHelperUtil__sinit = 1
	Object__clinit()
	AuthenticationHelperUtil__sv_instance = AuthenticationHelperUtil__new_0()
	return 0
	return 0
}
func AuthenticationHelperUtil__initFields(this int64) int64 {
	AuthenticationHelperUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationHelperUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AuthenticationHelperUtil__initFields(this)
	return 0
}
func AuthenticationHelperUtil__new_0() int64 {
	AuthenticationHelperUtil__clinit()
	var this int64 = jnew(jcid_AuthenticationHelperUtil, jsize_AuthenticationHelperUtil)
	_ = this
	AuthenticationHelperUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationHelperUtil__s_getInstance_0() int64 {
	AuthenticationHelperUtil__clinit()
	return AuthenticationHelperUtil__sget_instance()
	return 0
	return 0
}
func AuthenticationHelperUtil__m_isAuthorized_2__pOS(this int64, p_authenticationHelper int64, p_filePath int64) int64 {
	var l_authenticationHelper int64 = p_authenticationHelper
	_ = l_authenticationHelper
	var l_filePath int64 = p_filePath
	_ = l_filePath
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(AuthenticationHelperUtil__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), l_filePath), this, jr_literal(&jls_ba64d6dd086a, "isAuthorized()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_endIndex int64 = jm_getLastSeparatorIndex_1__hS(HttpRequestUtil__s_getInstance_0(), l_filePath)
	_ = l_endIndex
	if (jexc != 0) {
		return 0
	}
	var l_fullPath int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), jm_substring_2__hII(l_filePath, 0, l_endIndex)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_fullPath
	if (jexc != 0) {
		return 0
	}
	var l_downloadFilePermissions int64 = HttpFilePermissions__new_1(l_fullPath)
	_ = l_downloadFilePermissions
	if (jexc != 0) {
		return 0
	}
	var l_userRoles int64 = jm_getUserRoles_0(l_downloadFilePermissions)
	_ = l_userRoles
	if (jexc != 0) {
		return 0
	}
	var l_userRole int64 = jm_getRole_0(l_authenticationHelper)
	_ = l_userRole
	if (jexc != 0) {
		return 0
	}
	var l_basicUserRole int64 = jm_getBasicUserRole_0(l_userRole)
	_ = l_basicUserRole
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hO(l_userRoles, l_basicUserRole)) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationHelperUtil__uget_logUtil(this), jr_literal(&jls_a48d708c0a73, "Authorized"), this, jr_literal(&jls_ba64d6dd086a, "isAuthorized()"))
			if (jexc != 0) {
				return 0
			}
		}
		return 1
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationHelperUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_d5da5b6f33b6, "Not Authorized: "), jm_toString_0(l_basicUserRole)), this, jr_literal(&jls_ba64d6dd086a, "isAuthorized()"))
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	return 0
	return 0
}
var jls_ba64d6dd086a int64 = 0
var jls_a48d708c0a73 int64 = 0
var jls_d5da5b6f33b6 int64 = 0

