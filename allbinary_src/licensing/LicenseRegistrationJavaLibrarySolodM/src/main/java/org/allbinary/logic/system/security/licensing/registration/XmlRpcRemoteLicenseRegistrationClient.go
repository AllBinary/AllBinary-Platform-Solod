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
// jpackage org.allbinary.logic.system.security.licensing.registration
// jclass XmlRpcRemoteLicenseRegistrationClient extends XmlRpcAbeClient
// jfield XmlRpcRemoteLicenseRegistrationClient logUtil PAGE
var XmlRpcRemoteLicenseRegistrationClient__sinit int64 = 0
func XmlRpcRemoteLicenseRegistrationClient__clinit() int64 {
	if (XmlRpcRemoteLicenseRegistrationClient__sinit != 0) {
		return 0
	}
	XmlRpcRemoteLicenseRegistrationClient__sinit = 1
	XmlRpcAbeClient__clinit()
	return 0
	return 0
}
func XmlRpcRemoteLicenseRegistrationClient__initFields(this int64) int64 {
	XmlRpcRemoteLicenseRegistrationClient__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	XmlRpcRemoteLicenseRegistrationClient__uset_PAGE(this, jr_literal(&jls_b92f93205799, "licenseregistrationserverssl.php"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlRpcRemoteLicenseRegistrationClient__init_1(this int64, p_clientInfo int64) int64 {
	var l_clientInfo int64 = p_clientInfo
	_ = l_clientInfo
	XmlRpcAbeClient__init_2(this, l_clientInfo, jr_literal(&jls_2eb91cfcdf81, "LicenseRegistrationServer.process"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcRemoteLicenseRegistrationClient__initFields(this)
	jm_setServer_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlRpcRemoteLicenseRegistrationClient__new_1(p_clientInfo int64) int64 {
	XmlRpcRemoteLicenseRegistrationClient__clinit()
	var this int64 = jnew(jcid_XmlRpcRemoteLicenseRegistrationClient, jsize_XmlRpcRemoteLicenseRegistrationClient)
	_ = this
	XmlRpcRemoteLicenseRegistrationClient__init_1(this, p_clientInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlRpcRemoteLicenseRegistrationClient__m_get_2__pOO(this int64, p_anyType int64, p_cryptInterface int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_cryptInterface int64 = p_cryptInterface
	_ = l_cryptInterface
	for {
		var l_server int64 = jm_getLicenseServer_1__hI(XmlRpcRemoteLicenseRegistrationClient__u_getClientInfo_0(this), jm_getServer_0(this))
		_ = l_server
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, XmlRpcRemoteLicenseRegistrationClient__uget_TRYING(this))
		if (jexc != 0) {
			break
		}
		jm_appendint_1__hI(l_stringBuffer, jm_getServer_0(this))
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, XmlRpcRemoteLicenseRegistrationClient__uget_SEP(this))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_server)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), jr_concat(jgetf_START_LABEL(CommonLabels__s_getInstance_0()), jm_toString_0(l_stringBuffer)), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		var l_param int64 = BasicArrayListD__new_0()
		_ = l_param
		if (jexc != 0) {
			break
		}
		var l_serverUrl int64 = jm_getLicenseServer_1__hI(XmlRpcRemoteLicenseRegistrationClient__u_getClientInfo_0(this), jm_getServer_0(this))
		_ = l_serverUrl
		if (jexc != 0) {
			break
		}
		var l_index int64 = jm_lastIndexOf_1__hS(l_serverUrl, jr_literal(&jls_bc35ab27cca2, "/"))
		_ = l_index
		if (jexc != 0) {
			break
		}
		l_serverUrl = jr_concat(jm_substring_2__hII(l_serverUrl, 0, ji((l_index + 1))), XmlRpcRemoteLicenseRegistrationClient__uget_PAGE(this))
		if (jexc != 0) {
			break
		}
		var l_xmlRpcClient int64 = XmlRpcClient__new_1(l_serverUrl)
		_ = l_xmlRpcClient
		if (jexc != 0) {
			break
		}
		jm_setClient_1__hO(this, l_xmlRpcClient)
		if (jexc != 0) {
			break
		}
		jm_setBasicAuthentication_2__hSS(l_xmlRpcClient, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_hashtable int64 = l_anyType
		_ = l_hashtable
		jm_putF_3__hSOS(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), jr_concat(jr_strOf(XmlRpcRemoteLicenseRegistrationClient__uget_CLIENT_INFO(this)), jm_toString_0(l_hashtable)), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_add_1__hO(l_param, l_hashtable)
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_executeWithCrypt_3__hUOO(l_xmlRpcClient, jm_getRemoteMethod_0(this), l_param, l_cryptInterface)
		_ = l_result
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), jr_concat(jr_strOf(XmlRpcRemoteLicenseRegistrationClient__uget_RESULT(this)), jm_toString_0(l_result)), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		XmlRpcRemoteLicenseRegistrationClient__uset_isOnline(this, 1)
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_IOException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_putF_3__hSOS(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), jr_concat(jr_strOf(XmlRpcRemoteLicenseRegistrationClient__uget_TRYING_OTHER_SERVERS(this)), jm_getStackTrace_1__hU(ExceptionUtil__s_getInstance_0(), l_e)), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
		if jt(jnot(jm_startsWith_1__hU(jm_getMessage_0(l_e), XmlRpcRemoteLicenseRegistrationClient__uget_HOST_NOT_RESOLVED(this)))) {
			return jm_tryAnother_1__hO(this, l_anyType)
		} else {
			jthrow(Exception__new_1(XmlRpcRemoteLicenseRegistrationClient__uget_HOST_NOT_RESOLVED_MSG(this)))
			if (jexc != 0) {
				return 0
			}
		}
	} else if ((jexc != 0) && (jr_catch(jcid_XmlRpcException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hUOSU(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), XmlRpcRemoteLicenseRegistrationClient__uget_SERVER_REPORTED_ERROR(this), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		return jm_tryAnother_1__hO(this, l_anyType)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hUOSU(XmlRpcRemoteLicenseRegistrationClient__uget_logUtil(this), XmlRpcRemoteLicenseRegistrationClient__uget_UNKNOWN_ERROR(this), this, jgetf_GET(XmlRpcRemoteLicenseRegistrationClient__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		return jm_tryAnother_1__hO(this, l_anyType)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b92f93205799 int64 = 0
var jls_2eb91cfcdf81 int64 = 0
var jls_bc35ab27cca2 int64 = 0

