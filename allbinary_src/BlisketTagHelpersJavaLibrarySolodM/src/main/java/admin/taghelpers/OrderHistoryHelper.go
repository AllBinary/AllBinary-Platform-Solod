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
// jclass OrderHistoryHelper extends BasicTable
// jfield OrderHistoryHelper logUtil portion
var OrderHistoryHelper__sinit int64 = 0
func OrderHistoryHelper__clinit() int64 {
	if (OrderHistoryHelper__sinit != 0) {
		return 0
	}
	OrderHistoryHelper__sinit = 1
	BasicTable__clinit()
	return 0
	return 0
}
func OrderHistoryHelper__initFields(this int64) int64 {
	OrderHistoryHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryHelper__initFields(this)
	OrderHistoryHelper__uset_portion(this, Portion__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	OrderHistoryHelper__clinit()
	var this int64 = jnew(jcid_OrderHistoryHelper, jsize_OrderHistoryHelper)
	_ = this
	OrderHistoryHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_dropTable_0(OrderHistoryEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryHelper__uget_logUtil(this), l_success, this, jgetf_DROP(OrderHistoryHelper__uget_commonStrings(this)))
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
		var l_error int64 = jr_literal(&jls_b49399b3c867, "Failed to drop order history table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryHelper__uget_commonStrings(this)), this, jgetf_DROP(OrderHistoryHelper__uget_commonStrings(this)), l_e)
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
func OrderHistoryHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(OrderHistoryEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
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
		var l_error int64 = jr_literal(&jls_6f87e1bf11cd, "Failed to create new order history table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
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
func OrderHistoryHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_restoreTable_2__hUO(AbSqlTableUtil__s_getInstance_0(), OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
			if (jexc != 0) {
				break
			}
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_360090edc7b3, "Failed to restore backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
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
func OrderHistoryHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hU(AbSqlTableUtil__s_getInstance_0(), OrderHistoryEntityFactory__s_getInstance_0())
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
			if (jexc != 0) {
				break
			}
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_14fb5d966444, "Failed to make backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
var jls_b49399b3c867 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_6f87e1bf11cd int64 = 0
var jls_f06c9e679dc5 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0

