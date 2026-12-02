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
// jclass WorkFlowRequestHelper extends ModifyTable
// jfield WorkFlowRequestHelper logUtil abeClientInformation workFlowInterface
var WorkFlowRequestHelper__sinit int64 = 0
func WorkFlowRequestHelper__clinit() int64 {
	if (WorkFlowRequestHelper__sinit != 0) {
		return 0
	}
	WorkFlowRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func WorkFlowRequestHelper__initFields(this int64) int64 {
	WorkFlowRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WorkFlowRequestHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowRequestHelper__initFields(this)
	WorkFlowRequestHelper__uset_workFlowInterface(this, jm_getInstance_3__hOOO(NewWorkFlowFactory__s_getInstance_0(), WorkFlowRequestHelper__uget_abeClientInformation(this), l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	WorkFlowRequestHelper__clinit()
	var this int64 = jnew(jcid_WorkFlowRequestHelper, jsize_WorkFlowRequestHelper)
	_ = this
	WorkFlowRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowRequestHelper__m_delete_0(this int64) int64 {
	for {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			break
		}
		jm_delete_2__hSS(jm_create2_0(WorkFlowEntityFactory__s_getInstance_0()), jm_getName_0(WorkFlowRequestHelper__uget_workFlowInterface(this)), jgetf_EMPTY_STRING(l_stringUtil))
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b5d90011b1af, "Successfully Removed the workflow with "), jgetf_NAME(WorkFlowData__s_getInstance_0())), jr_literal(&jls_1fcfe141a0ff, "= ")), jm_getName_0(WorkFlowRequestHelper__uget_workFlowInterface(this))), jr_literal(&jls_aaf79b1686bc, " from "))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(WorkFlowRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		for {
			var l_error int64 = jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_59cc33193ed5, "Failed to remove workflow with "), jgetf_NAME(WorkFlowData__s_getInstance_0())), jr_literal(&jls_1fcfe141a0ff, "= ")), jm_getName_0(WorkFlowRequestHelper__uget_workFlowInterface(this))), jr_literal(&jls_aaf79b1686bc, " from "))
			_ = l_error
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(WorkFlowRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
				if (jexc != 0) {
					break
				}
			}
			jthrow(Exception__new_1(l_e))
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			var l_error int64 = jr_literal(&jls_c0fb674c6833, "Failed to get data from workflowinterface to set error string")
			_ = l_error
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(WorkFlowRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e2)
				if (jexc != 0) {
					return 0
				}
			}
			return l_error
		}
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
func WorkFlowRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f74c6bacb391, "New User Successfully added to the Users Table")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(WorkFlowRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_81b54e953c40, "add()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_305c7b3d27fa, "Failed to add User")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_81b54e953c40, "add()"), l_e)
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
func WorkFlowRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_431e78678af1, "Updated WorkFlow Successfully")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(WorkFlowRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_eeb4be230c4f, "Failed to update WorkFlow")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(WorkFlowRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
var jls_b5d90011b1af int64 = 0
var jls_1fcfe141a0ff int64 = 0
var jls_aaf79b1686bc int64 = 0
var jls_096090baca91 int64 = 0
var jls_59cc33193ed5 int64 = 0
var jls_c0fb674c6833 int64 = 0
var jls_f74c6bacb391 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_305c7b3d27fa int64 = 0
var jls_431e78678af1 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_eeb4be230c4f int64 = 0

