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
// jclass ShippingAddressHelper extends BasicTable
// jfield ShippingAddressHelper logUtil stringUtil weblisketSession request userName streetAddress portion
var ShippingAddressHelper__sinit int64 = 0
func ShippingAddressHelper__clinit() int64 {
	if (ShippingAddressHelper__sinit != 0) {
		return 0
	}
	ShippingAddressHelper__sinit = 1
	BasicTable__clinit()
	return 0
	return 0
}
func ShippingAddressHelper__initFields(this int64) int64 {
	ShippingAddressHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ShippingAddressHelper__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingAddressHelper__initFields(this)
	ShippingAddressHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	ShippingAddressHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	ShippingAddressHelper__uset_portion(this, Portion__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	jm_getAddressForm_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	ShippingAddressHelper__clinit()
	var this int64 = jnew(jcid_ShippingAddressHelper, jsize_ShippingAddressHelper)
	_ = this
	ShippingAddressHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingAddressHelper__m_getAddressForm_0(this int64) int64 {
	ShippingAddressHelper__uset_userName(this, jm_getParameter_1__hS(ShippingAddressHelper__uget_request(this), UserData__sget_USERNAME()))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((ShippingAddressHelper__uget_userName(this) == 0))) {
		ShippingAddressHelper__uset_userName(this, jm_getParameter_1__hS(ShippingAddressHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME()))
		if (jexc != 0) {
			return 0
		}
	}
	ShippingAddressHelper__uset_streetAddress(this, StreetAddress__new_1(ShippingAddressHelper__uget_request(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_drop_0(ShippingAddressesEntity__new_1(jgetf_EMPTY_STRING(ShippingAddressHelper__uget_stringUtil(this))))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jgetf_DROP(ShippingAddressHelper__uget_commonStrings(this)))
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
		var l_error int64 = jr_literal(&jls_590ed550cef5, "Failed to drop Admin table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jgetf_DROP(ShippingAddressHelper__uget_commonStrings(this)), l_e)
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
func ShippingAddressHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(ShippingAddressesEntity__new_1(jgetf_EMPTY_STRING(ShippingAddressHelper__uget_stringUtil(this))))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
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
		var l_error int64 = jr_literal(&jls_b1bf06793be2, "Failed to create user table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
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
func ShippingAddressHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_restoreTable_2__hOO(AbSqlTableUtil__s_getInstance_0(), ShippingAddressesEntity__new_1(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())), ShippingAddressHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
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
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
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
func ShippingAddressHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_6cd32521ebb8, "Backup Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hO(AbSqlTableUtil__s_getInstance_0(), ShippingAddressesEntity__new_1(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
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
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
func ShippingAddressHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_aba2a09e7dcf, "Successfully Added Shipping Address")
		_ = l_success
		jm_add_1__hO(jm_getInstance_1__hS(ShippingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))), ShippingAddressHelper__uget_streetAddress(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_67d0156b6733, "insert"))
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
		var l_error int64 = jr_literal(&jls_0e1965ee7dff, "Failed to add Shipping streetAddress")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_67d0156b6733, "insert"), l_e)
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
func ShippingAddressHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_39367df9ac3f, "Successfully Updated Shipping Address")
		_ = l_success
		jm_update_1__hO(jm_getInstance_1__hS(ShippingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))), ShippingAddressHelper__uget_streetAddress(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), jr_literal(&jls_0fd7e06e9f15, "Successfull update of a Users Shipping Address table"), this, jr_literal(&jls_50014ca3a348, "update()"))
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
		var l_error int64 = jr_literal(&jls_0bbb726e4eb4, "Failed update of a Users Shipping Address Table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_d6b2337271d4, "update"), l_e)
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
func ShippingAddressHelper__m_setToBillingAddress_0(this int64) int64 {
	for {
		var l_streetAddress int64 = jm_getDefault_0(jm_getInstance_1__hS(BillingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))))
		_ = l_streetAddress
		if (jexc != 0) {
			break
		}
		if jt(jb((l_streetAddress != 0))) {
			jm_add_1__hO(jm_getInstance_1__hS(ShippingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))), l_streetAddress)
			if (jexc != 0) {
				break
			}
		} else {
			return jr_literal(&jls_8c779f2203fe, "No Billing Address")
		}
		return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_599cf04bbb24, "Failed Setting Shipping address to Billing Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_6516d5681462, "setToBillingAddress()"), l_e)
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
func ShippingAddressHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_b9993982ad3c, "Successfully Removed Shipping Address")
		_ = l_success
		jm_remove_1__hO(jm_getInstance_1__hS(ShippingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))), Integer__new_1(jm_getId_0(ShippingAddressHelper__uget_streetAddress(this))))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa84faa12a82, "remove()"))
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
		var l_error int64 = jr_literal(&jls_759b2ebdcf2a, "Failed to remove Shipping Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa84faa12a82, "remove()"), l_e)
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
func ShippingAddressHelper__m_set_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_efbe923eb8ea, "Successfully Set Shipping Address")
		_ = l_success
		jm_setDefault_1__hS(jm_getInstance_1__hS(ShippingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(ShippingAddressHelper__uget_weblisketSession(this))), jm_getId_0(ShippingAddressHelper__uget_streetAddress(this)))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ShippingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_e5bd456ecf58, "set()"))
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
		var l_error int64 = jr_literal(&jls_dca19b29539f, "Failed to set Shipping Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ShippingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(ShippingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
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
var jls_590ed550cef5 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_b1bf06793be2 int64 = 0
var jls_f06c9e679dc5 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_6cd32521ebb8 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0
var jls_aba2a09e7dcf int64 = 0
var jls_67d0156b6733 int64 = 0
var jls_0e1965ee7dff int64 = 0
var jls_39367df9ac3f int64 = 0
var jls_0fd7e06e9f15 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_0bbb726e4eb4 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_8c779f2203fe int64 = 0
var jls_599cf04bbb24 int64 = 0
var jls_6516d5681462 int64 = 0
var jls_b9993982ad3c int64 = 0
var jls_aa84faa12a82 int64 = 0
var jls_759b2ebdcf2a int64 = 0
var jls_efbe923eb8ea int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_dca19b29539f int64 = 0

