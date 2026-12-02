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
// jpackage admin.tags
// jclass AuthenticationTag extends CustomTagSupport
// jfield AuthenticationTag logUtil command userName password newPassword roles propertiesHashMap
var AuthenticationTag__sinit int64 = 0
func AuthenticationTag__clinit() int64 {
	if (AuthenticationTag__sinit != 0) {
		return 0
	}
	AuthenticationTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func AuthenticationTag__initFields(this int64) int64 {
	AuthenticationTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationTag__initFields(this)
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	AuthenticationTag__uset_userName(this, jgetf_EMPTY_STRING(l_stringUtil))
	AuthenticationTag__uset_password(this, jgetf_EMPTY_STRING(l_stringUtil))
	return 0
	return 0
}
func AuthenticationTag__new_0() int64 {
	AuthenticationTag__clinit()
	var this int64 = jnew(jcid_AuthenticationTag, jsize_AuthenticationTag)
	_ = this
	AuthenticationTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationTag__m_setCommand_1__pS(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	AuthenticationTag__uset_command(this, l_command)
	return 0
	return 0
}
func AuthenticationTag__m_setUserName_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	AuthenticationTag__uset_userName(this, l_userName)
	return 0
	return 0
}
func AuthenticationTag__m_setPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	AuthenticationTag__uset_password(this, l_value)
	return 0
	return 0
}
func AuthenticationTag__m_setNewPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	AuthenticationTag__uset_newPassword(this, l_value)
	return 0
	return 0
}
func AuthenticationTag__m_setRoles_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	AuthenticationTag__uset_roles(this, l_values)
	return 0
	return 0
}
func AuthenticationTag__m_changePassword_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationRequestHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_f5088968801c, "changePassword"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"), l_e)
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
func AuthenticationTag__m_newPassword_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationRequestHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_0faee1215ca7, "newPassword"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_df3804c4481e, "newPassword()"), l_e)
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
func AuthenticationTag__m_invalidateSession_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_57f7bb92b5de, "invalidateSession"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_resultInteger int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_resultInteger
		if (jexc != 0) {
			break
		}
		return jm_intValue_0(l_resultInteger)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_e47c2580a657, "invalidateSession()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return TagSupport__sget_SKIP_BODY()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationTag__m_isSessionOld_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_a05ef60dce0e, "isSessionOld"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_resultBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_resultBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_resultBoolean)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"), l_e)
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
func AuthenticationTag__m_isRoleValid_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationRequestHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_methodParams int64 = jr_aput(jr_aput(jr_aput(jr_newArray(3), 0, jr_classNameOf(AuthenticationTag__uget_userName(this))), 1, jr_classNameOf(AuthenticationTag__uget_password(this))), 2, jr_classNameOf(AuthenticationTag__uget_roles(this)))
		_ = l_methodParams
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSA(l_addressHelperClass, jr_literal(&jls_34aff970e7b9, "isRoleValid"), l_methodParams)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_methodArgs int64 = jr_aput(jr_aput(jr_aput(jr_newArray(3), 0, AuthenticationTag__uget_userName(this)), 1, AuthenticationTag__uget_password(this)), 2, AuthenticationTag__uget_roles(this))
		_ = l_methodArgs
		var l_resultBoolean int64 = jm_invoke_2__hOA(l_method, l_anyType, l_methodArgs)
		_ = l_resultBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_resultBoolean)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_ac07f07fe93a, "isRoleValid()"), l_e)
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
func AuthenticationTag__m_validRole_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_5e964c6c22b4, "validRole"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_ce6bb3305656, "Failed to set valid role")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_8bd5183711b0, "validRole()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationTag__m_invalidRole_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_4ad0b25c6a71, "invalidRole"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_faf4e3ee7044, "Failed to set role invalid")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_3dfd1dd8341e, "invalidRole()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationTag__m_isAuthenticationSessionValid_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_methodParams int64 = jr_aput(jr_newArray(1), 0, jr_classNameOf(AuthenticationTag__uget_roles(this)))
		_ = l_methodParams
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSA(l_addressHelperClass, jr_literal(&jls_6ae543428571, "isAuthenticationSessionValid"), l_methodParams)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_methodArgs int64 = jr_aput(jr_newArray(1), 0, AuthenticationTag__uget_roles(this))
		_ = l_methodArgs
		var l_resultBoolean int64 = jm_invoke_2__hOA(l_method, l_anyType, l_methodArgs)
		_ = l_resultBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_resultBoolean)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_c2d0ce27f342, "isAuthenticationSessionValid()"), l_e)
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
func AuthenticationTag__m_processIfNewLogin_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_methodParams int64 = jr_aput(jr_aput(jr_newArray(2), 0, jr_classNameOf(AuthenticationTag__uget_userName(this))), 1, jr_classNameOf(AuthenticationTag__uget_password(this)))
		_ = l_methodParams
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSA(l_helperClass, jr_literal(&jls_ebbb5a62d1a2, "processIfNewLogin"), l_methodParams)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_methodArgs int64 = jr_aput(jr_aput(jr_newArray(2), 0, AuthenticationTag__uget_userName(this)), 1, AuthenticationTag__uget_password(this))
		_ = l_methodArgs
		var l_resultBoolean int64 = jm_invoke_2__hOA(l_method, l_anyType, l_methodArgs)
		_ = l_resultBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_resultBoolean)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_479303e82260, "processIfNewLogin()"), l_e)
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
func AuthenticationTag__m_processInvalidation_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hOU(AuthenticationHelperFactory__new_0(), AuthenticationTag__uget_propertiesHashMap(this), AuthenticationTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_ea6eaf094fd4, "processInvalidation"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_resultBoolean int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_resultBoolean
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_resultBoolean)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_c1fbb4f90f88, "isSetToInvalidate()"), l_e)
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
func AuthenticationTag__m_doStartTag_0(this int64) int64 {
	for {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_request int64 = jm_getRequest_0(AuthenticationTag__uget_pageContext(this))
			_ = l_request
			if (jexc != 0) {
				break
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6713935e1579, " Request URI: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getRequestURI_0(l_request))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((AuthenticationTag__uget_command(this) != 0))) {
			AuthenticationTag__uset_propertiesHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_NEWPASSWORD()) == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_dc42a3a1b732, "New Password"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jnot(jm_newPassword_0(this))) {
					jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_c1476d864384, "New Password Request Failed.<p/>"))
					if (jexc != 0) {
						break
					}
					return AuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
				} else {
					jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_9078c51b718e, "New Password Was Sent.<p/>"))
					if (jexc != 0) {
						break
					}
					return AuthenticationTag__uget_SKIP_BODY(this)
				}
			} else if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_CHANGEPASSWORD()) == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_78f28a6605f4, "Change Password"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jnot(jm_changePassword_0(this))) {
					jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_7e28bceb5eea, "Password Change Attempt Failed.<p/>"))
					if (jexc != 0) {
						break
					}
					return AuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
				} else {
					jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_bd0e3e450985, "Password Changed Successfully.<p/>"))
					if (jexc != 0) {
						break
					}
					return AuthenticationTag__uget_SKIP_BODY(this)
				}
			} else if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), WeblisketSessionData__sget_INVALIDATESESSION()) == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_93b55b80b365, "INVALIDATESESSION"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				return jm_invalidateSession_0(this)
			} else {
				if jt(jm_isSessionOld_0(this)) {
					if jt(jm_processInvalidation_0(this)) {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_8332c706ed3f, "Processing Invalidation"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_e858240ad326, "Please login again.<p>"))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return TagSupport__sget_SKIP_BODY()
						} else {
							return TagSupport__sget_EVAL_BODY_INCLUDE()
						}
					} else {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_c658c189d4ed, "Preparing session for invalidation"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return TagSupport__sget_SKIP_BODY()
						} else {
							return TagSupport__sget_EVAL_BODY_INCLUDE()
						}
					}
				}
				if jt(jb((jt(jb((jt(jb((jt((jb((jt(jb((AuthenticationTag__uget_userName(this) == 0))) || jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_userName(this), jgetf_EMPTY_STRING(l_stringUtil)) == 0))))))) && jt((jb((jt(jb((AuthenticationTag__uget_password(this) == 0))) || jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_password(this), jgetf_EMPTY_STRING(l_stringUtil)) == 0)))))))))) && jt(jb((AuthenticationTag__uget_roles(this) != 0)))))) && jt(jm_isAuthenticationSessionValid_0(this))))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_e76f4e6fdd3c, "Authenticated session is valid"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
						return TagSupport__sget_EVAL_BODY_INCLUDE()
					} else {
						return TagSupport__sget_SKIP_BODY()
					}
				}
				if jt(jb((jt(jb((jt(jb((AuthenticationTag__uget_userName(this) != 0))) && jt(jb((AuthenticationTag__uget_password(this) != 0)))))) && jt(jm_processIfNewLogin_0(this))))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_adf7cd173611, "Processing new login."), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jm_isRoleValid_0(this)) {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_8cd6cc344a60, "Role is valid - Processing new login"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_strOf(AuthenticationTag__u_validRole_0(this)))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return AuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
						} else {
							return AuthenticationTag__uget_SKIP_BODY(this)
						}
					} else {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_3c0321fcb84e, "Role is not valid - Processing new login"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_strOf(AuthenticationTag__u_invalidRole_0(this)))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return AuthenticationTag__uget_SKIP_BODY(this)
						} else {
							return AuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
						}
					}
				} else {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jr_literal(&jls_99c100c330c9, "Invalid Login"), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jt(jb((jt(jb((jt(jb((AuthenticationTag__uget_userName(this) != 0))) && jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_userName(this), jgetf_EMPTY_STRING(l_stringUtil)) != 0)))))) && jt(jb((AuthenticationTag__uget_password(this) != 0)))))) && jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_password(this), jgetf_EMPTY_STRING(l_stringUtil)) != 0)))))) {
						jm_print_1__hS(jm_getOut_0(AuthenticationTag__uget_pageContext(this)), jr_literal(&jls_46f3dd04ac33, "Sorry your username and/or password is invalid.<p/>"))
						if (jexc != 0) {
							break
						}
					}
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AuthenticationTag__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_68dc859e9ef3, "Major authentication error - userName: ")), AuthenticationTag__uget_userName(this)), jr_literal(&jls_d95efa92e494, " Password: ")), AuthenticationTag__uget_password(this)), jr_literal(&jls_c566f2c6fa1b, " Command: ")), AuthenticationTag__uget_command(this))), this, jgetf_DO_START_TAG(AuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_compareTo_1__hS(AuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
					return TagSupport__sget_SKIP_BODY()
				} else {
					return TagSupport__sget_EVAL_BODY_INCLUDE()
				}
			}
		}
		return AuthenticationTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(AuthenticationTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return AuthenticationTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(AuthenticationTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return AuthenticationTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f5088968801c int64 = 0
var jls_d8ae5a18f0dc int64 = 0
var jls_0faee1215ca7 int64 = 0
var jls_df3804c4481e int64 = 0
var jls_57f7bb92b5de int64 = 0
var jls_e47c2580a657 int64 = 0
var jls_a05ef60dce0e int64 = 0
var jls_620adcbcf06a int64 = 0
var jls_34aff970e7b9 int64 = 0
var jls_ac07f07fe93a int64 = 0
var jls_5e964c6c22b4 int64 = 0
var jls_ce6bb3305656 int64 = 0
var jls_8bd5183711b0 int64 = 0
var jls_4ad0b25c6a71 int64 = 0
var jls_faf4e3ee7044 int64 = 0
var jls_3dfd1dd8341e int64 = 0
var jls_6ae543428571 int64 = 0
var jls_c2d0ce27f342 int64 = 0
var jls_ebbb5a62d1a2 int64 = 0
var jls_479303e82260 int64 = 0
var jls_ea6eaf094fd4 int64 = 0
var jls_c1fbb4f90f88 int64 = 0
var jls_6713935e1579 int64 = 0
var jls_dc42a3a1b732 int64 = 0
var jls_c1476d864384 int64 = 0
var jls_9078c51b718e int64 = 0
var jls_78f28a6605f4 int64 = 0
var jls_7e28bceb5eea int64 = 0
var jls_bd0e3e450985 int64 = 0
var jls_93b55b80b365 int64 = 0
var jls_8332c706ed3f int64 = 0
var jls_e858240ad326 int64 = 0
var jls_c658c189d4ed int64 = 0
var jls_e76f4e6fdd3c int64 = 0
var jls_adf7cd173611 int64 = 0
var jls_8cd6cc344a60 int64 = 0
var jls_3c0321fcb84e int64 = 0
var jls_99c100c330c9 int64 = 0
var jls_46f3dd04ac33 int64 = 0
var jls_68dc859e9ef3 int64 = 0
var jls_d95efa92e494 int64 = 0
var jls_c566f2c6fa1b int64 = 0

