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
// jpackage org.allbinary.logic.communication.xmlrpc
// jclass XmlRpcAbeClient extends Object
// jfield XmlRpcAbeClient logUtil commonStrings remoteMethod clientInfo client server start maxServers isDone START_SERVER TRYING SEP CLIENT_INFO RESULT INVALID EXCEPTION_IN_CLIENT SERVER_REPORTED_ERROR UNKNOWN_ERROR TRYING_OTHER_SERVERS HOST_NOT_RESOLVED_MSG HOST_NOT_RESOLVED myRandomFactory
var XmlRpcAbeClient__sinit int64 = 0
var XmlRpcAbeClient__sv_isOnline int64 = 0
func XmlRpcAbeClient__sget_isOnline() int64 {
	XmlRpcAbeClient__clinit()
	return XmlRpcAbeClient__sv_isOnline
	return 0
}
func XmlRpcAbeClient__sset_isOnline(v int64) int64 {
	XmlRpcAbeClient__clinit()
	XmlRpcAbeClient__sv_isOnline = v
	return v
	return 0
}
func XmlRpcAbeClient__clinit() int64 {
	if (XmlRpcAbeClient__sinit != 0) {
		return 0
	}
	XmlRpcAbeClient__sinit = 1
	Object__clinit()
	XmlRpcAbeClient__sv_isOnline = 1
	return 0
	return 0
}
func XmlRpcAbeClient__initFields(this int64) int64 {
	XmlRpcAbeClient__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_client(this, NullXmlRpcHandler__sget_NULL_XML_RPC_HANDLER())
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_START_SERVER(this, jr_literal(&jls_49f8b8f3bc8f, "Start With Server #"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_TRYING(this, jr_literal(&jls_0befba7b1094, "Trying Server #"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_SEP(this, jgetf_COLON_SEP(CommonLabels__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_CLIENT_INFO(this, jr_literal(&jls_de17c5f67da9, "Client Info: \x0a"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_RESULT(this, jr_concat(jgetf_RESULT_(CommonLabels__s_getInstance_0()), jgetf_NEW_LINE(CommonSeps__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_INVALID(this, jr_literal(&jls_6468e4263ad8, "License data is Invalid Trying Other Servers"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_EXCEPTION_IN_CLIENT(this, jr_literal(&jls_0496b206ea6f, "Exception in client"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_SERVER_REPORTED_ERROR(this, jr_literal(&jls_7dab5c2c8607, "Server reported error"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_UNKNOWN_ERROR(this, jr_literal(&jls_fbabc48664d6, "Unknown License Retrieval Failure"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_TRYING_OTHER_SERVERS(this, jr_literal(&jls_6f38cf4b2108, "IOException Trying Other Servers"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_HOST_NOT_RESOLVED_MSG(this, jr_literal(&jls_d6dc9d985006, "Not Trying Again Since Host Unresolved"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_HOST_NOT_RESOLVED(this, jr_literal(&jls_5d15bbb9a145, "Host is unresolved"))
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__uset_myRandomFactory(this, MyRandomFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlRpcAbeClient__init_2(this int64, p_clientInfo int64, p_remoteMethod int64) int64 {
	var l_clientInfo int64 = p_clientInfo
	_ = l_clientInfo
	var l_remoteMethod int64 = p_remoteMethod
	_ = l_remoteMethod
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XmlRpcAbeClient__initFields(this)
	XmlRpcAbeClient__uset_remoteMethod(this, l_remoteMethod)
	XmlRpcAbeClient__uset_clientInfo(this, l_clientInfo)
	if jt(jb((jm_getNumberOfLicenseServers_0(l_clientInfo) > 1))) {
		XmlRpcAbeClient__uset_maxServers(this, ji((jm_getNumberOfLicenseServers_0(l_clientInfo) - 2)))
		if (jexc != 0) {
			return 0
		}
		XmlRpcAbeClient__uset_start(this, ji((jm_getAbsoluteNextInt_1__hI(XmlRpcAbeClient__uget_myRandomFactory(this), XmlRpcAbeClient__uget_maxServers(this)) + 1)))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((jm_getNumberOfLicenseServers_0(l_clientInfo) == 1))) {
		XmlRpcAbeClient__uset_maxServers(this, 0)
		XmlRpcAbeClient__uset_start(this, 0)
	}
	XmlRpcAbeClient__uset_isDone(this, 0)
	XmlRpcAbeClient__uset_server(this, XmlRpcAbeClient__uget_start(this))
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, XmlRpcAbeClient__uget_START_SERVER(this))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(l_stringBuffer, jm_getServer_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, XmlRpcAbeClient__uget_SEP(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getLicenseServer_1__hI(l_clientInfo, jm_getServer_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(XmlRpcAbeClient__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_CONSTRUCTOR(XmlRpcAbeClient__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlRpcAbeClient__new_2(p_clientInfo int64, p_remoteMethod int64) int64 {
	XmlRpcAbeClient__clinit()
	var this int64 = jnew(jcid_XmlRpcAbeClient, jsize_XmlRpcAbeClient)
	_ = this
	XmlRpcAbeClient__init_2(this, p_clientInfo, p_remoteMethod)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlRpcAbeClient__m_get_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	ForcedLogUtil__s_log_2__hSO(jgetf_NOT_IMPLEMENTED(XmlRpcAbeClient__uget_commonStrings(this)), this)
	if (jexc != 0) {
		return 0
	}
	return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func XmlRpcAbeClient__m_tryAnother_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	if jt(jb((XmlRpcAbeClient__u_getServer_0(this) < XmlRpcAbeClient__u_getMaxServers_0(this)))) {
		jm_setServer_1__hI(this, ji((XmlRpcAbeClient__u_getServer_0(this) + 1)))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setServer_1__hI(this, 0)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jt(jb((XmlRpcAbeClient__u_getServer_0(this) != XmlRpcAbeClient__u_getStart_0(this)))) && jt(jnot(XmlRpcAbeClient__u_isIsDone_0(this)))))) {
		return jm_get_1__hO(this, l_anyType)
	} else {
		jm_setIsDone_1__hZ(this, 1)
		if (jexc != 0) {
			return 0
		}
	}
	jthrow(Exception__new_1(jr_literal(&jls_a42043ee6579, "Tried All Servers But Still Failed")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlRpcAbeClient__m_getClientInfo_0(this int64) int64 {
	return XmlRpcAbeClient__uget_clientInfo(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_getClient_0(this int64) int64 {
	return XmlRpcAbeClient__uget_client(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_setClient_1__pO(this int64, p_client int64) int64 {
	var l_client int64 = p_client
	_ = l_client
	XmlRpcAbeClient__uset_client(this, l_client)
	return 0
	return 0
}
func XmlRpcAbeClient__m_getServer_0(this int64) int64 {
	return XmlRpcAbeClient__uget_server(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_setServer_1__pI(this int64, p_server int64) int64 {
	var l_server int64 = p_server
	_ = l_server
	XmlRpcAbeClient__uset_server(this, l_server)
	return 0
	return 0
}
func XmlRpcAbeClient__m_getStart_0(this int64) int64 {
	return XmlRpcAbeClient__uget_start(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_setStart_1__pI(this int64, p_start int64) int64 {
	var l_start int64 = p_start
	_ = l_start
	XmlRpcAbeClient__uset_start(this, l_start)
	return 0
	return 0
}
func XmlRpcAbeClient__m_getMaxServers_0(this int64) int64 {
	return XmlRpcAbeClient__uget_maxServers(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_setMaxServers_1__pI(this int64, p_maxServers int64) int64 {
	var l_maxServers int64 = p_maxServers
	_ = l_maxServers
	XmlRpcAbeClient__uset_maxServers(this, l_maxServers)
	return 0
	return 0
}
func XmlRpcAbeClient__m_isIsDone_0(this int64) int64 {
	return XmlRpcAbeClient__uget_isDone(this)
	return 0
	return 0
}
func XmlRpcAbeClient__m_setIsDone_1__pZ(this int64, p_isDone int64) int64 {
	var l_isDone int64 = p_isDone
	_ = l_isDone
	XmlRpcAbeClient__uset_isDone(this, l_isDone)
	return 0
	return 0
}
func XmlRpcAbeClient__m_getRemoteMethod_0(this int64) int64 {
	return XmlRpcAbeClient__uget_remoteMethod(this)
	return 0
	return 0
}
var jls_49f8b8f3bc8f int64 = 0
var jls_0befba7b1094 int64 = 0
var jls_de17c5f67da9 int64 = 0
var jls_6468e4263ad8 int64 = 0
var jls_0496b206ea6f int64 = 0
var jls_7dab5c2c8607 int64 = 0
var jls_fbabc48664d6 int64 = 0
var jls_6f38cf4b2108 int64 = 0
var jls_d6dc9d985006 int64 = 0
var jls_5d15bbb9a145 int64 = 0
var jls_a42043ee6579 int64 = 0

