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
// jclass AdminConfigurationRequestHelper extends ModifyTable
// jfield AdminConfigurationRequestHelper logUtil request
var AdminConfigurationRequestHelper__sinit int64 = 0
func AdminConfigurationRequestHelper__clinit() int64 {
	if (AdminConfigurationRequestHelper__sinit != 0) {
		return 0
	}
	AdminConfigurationRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func AdminConfigurationRequestHelper__initFields(this int64) int64 {
	AdminConfigurationRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdminConfigurationRequestHelper__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(AdminConfigurationRequestHelper__uget_logUtil(this), jgetf_CONSTRUCTOR(AdminConfigurationRequestHelper__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(AdminConfigurationRequestHelper__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	AdminConfigurationRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	AdminConfigurationRequestHelper__clinit()
	var this int64 = jnew(jcid_AdminConfigurationRequestHelper, jsize_AdminConfigurationRequestHelper)
	_ = this
	AdminConfigurationRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdminConfigurationRequestHelper__m_insert_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationRequestHelper__uget_logUtil(this), jgetf_START(AdminConfigurationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
			if (jexc != 0) {
				break
			}
		}
		var l_success int64 = jr_literal(&jls_f79f4b901e60, "Successfully inserted AdminConfiguration")
		_ = l_success
		var l_adminConfigurationInterface int64 = AdminConfiguration__new_1(AdminConfigurationRequestHelper__uget_request(this))
		_ = l_adminConfigurationInterface
		if (jexc != 0) {
			break
		}
		jm_write_0(l_adminConfigurationInterface)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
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
		var l_error int64 = jr_literal(&jls_d91dccf6f8c4, "Failed to created AdminConfiguration")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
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
func AdminConfigurationRequestHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_46649909cd2e, "Successfully deleted AdminConfiguration")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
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
		var l_error int64 = jr_literal(&jls_2a41ac1e8c6a, "Failed to delete")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
func AdminConfigurationRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_50b274e3c4ed, "Updated AdminConfiguration Successful")
		_ = l_success
		var l_adminConfigurationInterface int64 = AdminConfiguration__new_1(AdminConfigurationRequestHelper__uget_request(this))
		_ = l_adminConfigurationInterface
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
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
		var l_error int64 = jr_literal(&jls_a7bd59839ab8, "Failed to update")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
var jls_aa15dcbfb86f int64 = 0
var jls_f79f4b901e60 int64 = 0
var jls_d91dccf6f8c4 int64 = 0
var jls_46649909cd2e int64 = 0
var jls_096090baca91 int64 = 0
var jls_2a41ac1e8c6a int64 = 0
var jls_50b274e3c4ed int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_a7bd59839ab8 int64 = 0

