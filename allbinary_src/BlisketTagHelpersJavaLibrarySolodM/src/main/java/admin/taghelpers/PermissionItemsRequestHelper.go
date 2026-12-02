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
// jclass PermissionItemsRequestHelper extends ModifyTable
// jfield PermissionItemsRequestHelper logUtil basicItemData request id enabled number who what type remoteAddr startTime endTime price timeEntered lastModified
var PermissionItemsRequestHelper__sinit int64 = 0
func PermissionItemsRequestHelper__clinit() int64 {
	if (PermissionItemsRequestHelper__sinit != 0) {
		return 0
	}
	PermissionItemsRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func PermissionItemsRequestHelper__initFields(this int64) int64 {
	PermissionItemsRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PermissionItemsRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__initFields(this)
	PermissionItemsRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PermissionItemsRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	PermissionItemsRequestHelper__clinit()
	var this int64 = jnew(jcid_PermissionItemsRequestHelper, jsize_PermissionItemsRequestHelper)
	_ = this
	PermissionItemsRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PermissionItemsRequestHelper__m_getFormData_0(this int64) int64 {
	PermissionItemsRequestHelper__uset_id(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_ID(PermissionItemsRequestHelper__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_number(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_NUMBER(PermissionItemsRequestHelper__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_enabled(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_ENABLE(EntryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_who(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_WHO()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_what(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_WHAT()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_type(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_TYPE()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_remoteAddr(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_REMOTE_ADDR()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_startTime(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_START_TIME()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_endTime(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), PermissionItemData__sget_END_TIME()))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_price(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_PRICE(PermissionItemsRequestHelper__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_timeEntered(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_TIMECREATED(EntryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelper__uset_lastModified(this, jm_getParameter_1__hS(PermissionItemsRequestHelper__uget_request(this), jgetf_LASTMODIFIED(EntryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PermissionItemsRequestHelper__m_getHashMap_0(this int64) int64 {
	var l_values int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_values
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_ID(PermissionItemsRequestHelper__uget_basicItemData(this)), PermissionItemsRequestHelper__uget_id(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_NUMBER(PermissionItemsRequestHelper__uget_basicItemData(this)), PermissionItemsRequestHelper__uget_number(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_ENABLE(EntryData__s_getInstance_0()), PermissionItemsRequestHelper__uget_enabled(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_WHO(), PermissionItemsRequestHelper__uget_who(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_WHAT(), PermissionItemsRequestHelper__uget_what(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_TYPE(), PermissionItemsRequestHelper__uget_type(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_REMOTE_ADDR(), PermissionItemsRequestHelper__uget_remoteAddr(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_START_TIME(), PermissionItemsRequestHelper__uget_startTime(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, PermissionItemData__sget_END_TIME(), PermissionItemsRequestHelper__uget_endTime(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_PRICE(PermissionItemsRequestHelper__uget_basicItemData(this)), PermissionItemsRequestHelper__uget_price(this))
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
	_ = l_time
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_values, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()), l_time)
	if (jexc != 0) {
		return 0
	}
	return l_values
	return 0
	return 0
}
func PermissionItemsRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_calendar int64 = Calendar__s_getInstance_0()
		_ = l_calendar
		if (jexc != 0) {
			break
		}
		var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
		_ = l_time
		if (jexc != 0) {
			break
		}
		var l_values int64 = BasicArrayListD__new_0()
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_id(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_number(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_enabled(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_who(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_what(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_type(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_remoteAddr(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_startTime(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_endTime(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, PermissionItemsRequestHelper__uget_price(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, l_time)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, l_time)
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(jm_getPermissionItemsEntityInstance_0(PermissionItemsEntityFactory__s_getInstance_0()), l_values)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_concat(jr_concat(jr_literal(&jls_c36333acc3d1, "Successfully inserted "), PermissionItemsRequestHelper__uget_id(this)), jr_literal(&jls_ca5dfd94c274, " into items table"))
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PermissionItemsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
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
		var l_error int64 = jr_concat(jr_concat(jr_literal(&jls_8a7fb69f2b18, "Failed to insert "), PermissionItemsRequestHelper__uget_id(this)), jr_literal(&jls_ca5dfd94c274, " into items table"))
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PermissionItemsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(PermissionItemsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_8063e27a51e0, "inserts()"), l_e)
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
func PermissionItemsRequestHelper__m_delete_0(this int64) int64 {
	for {
		jm_delete_1__hS(jm_getPermissionItemsEntityInstance_0(PermissionItemsEntityFactory__s_getInstance_0()), PermissionItemsRequestHelper__uget_id(this))
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_2a9b0ad041b4, "Successfully deleted")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PermissionItemsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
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
			jm_put_4__hSOSU(PermissionItemsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(PermissionItemsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
func PermissionItemsRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_d69552082b60, "Update Pricing Successful")
		_ = l_success
		var l_values int64 = jm_getHashMap_0(this)
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_update_1__hO(jm_getPermissionItemsEntityInstance_0(PermissionItemsEntityFactory__s_getInstance_0()), l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PermissionItemsRequestHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), PermissionItemsRequestHelper__uget_id(this)), jgetf_SPACE(CommonSeps__s_getInstance_0())), l_success)), this, jr_literal(&jls_50014ca3a348, "update()"))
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
		var l_error int64 = jr_concat(jr_literal(&jls_59a0e3eb8ecd, "Failed to update: "), PermissionItemsRequestHelper__uget_id(this))
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PermissionItemsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(PermissionItemsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
var jls_c36333acc3d1 int64 = 0
var jls_ca5dfd94c274 int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_8a7fb69f2b18 int64 = 0
var jls_8063e27a51e0 int64 = 0
var jls_2a9b0ad041b4 int64 = 0
var jls_096090baca91 int64 = 0
var jls_2a41ac1e8c6a int64 = 0
var jls_d69552082b60 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_59a0e3eb8ecd int64 = 0

