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
// jclass BillingAddressHelper extends Table
// jfield BillingAddressHelper logUtil stringUtil weblisketSession request userName streetAddress portion
var BillingAddressHelper__sinit int64 = 0
func BillingAddressHelper__clinit() int64 {
	if (BillingAddressHelper__sinit != 0) {
		return 0
	}
	BillingAddressHelper__sinit = 1
	Table__clinit()
	return 0
	return 0
}
func BillingAddressHelper__initFields(this int64) int64 {
	BillingAddressHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BillingAddressHelper__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Table__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BillingAddressHelper__initFields(this)
	BillingAddressHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	BillingAddressHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	BillingAddressHelper__uset_portion(this, Portion__new_1(l_hashMap))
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
func BillingAddressHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	BillingAddressHelper__clinit()
	var this int64 = jnew(jcid_BillingAddressHelper, jsize_BillingAddressHelper)
	_ = this
	BillingAddressHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BillingAddressHelper__m_getAddressForm_0(this int64) int64 {
	BillingAddressHelper__uset_userName(this, jm_getParameter_1__hS(BillingAddressHelper__uget_request(this), UserData__sget_USERNAME()))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((BillingAddressHelper__uget_userName(this) == 0))) {
		BillingAddressHelper__uset_userName(this, jm_getParameter_1__hS(BillingAddressHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME()))
		if (jexc != 0) {
			return 0
		}
	}
	BillingAddressHelper__uset_streetAddress(this, StreetAddress__new_1(BillingAddressHelper__uget_request(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_drop_0(BillingAddressesEntity__new_1(jgetf_EMPTY_STRING(BillingAddressHelper__uget_stringUtil(this))))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jgetf_DROP(BillingAddressHelper__uget_commonStrings(this)))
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
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jgetf_DROP(BillingAddressHelper__uget_commonStrings(this)), l_e)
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
func BillingAddressHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(BillingAddressesEntity__new_1(jgetf_EMPTY_STRING(BillingAddressHelper__uget_stringUtil(this))))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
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
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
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
func BillingAddressHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_billingAddressesEntity int64 = BillingAddressesEntity__new_1(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_billingAddressesEntity
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_restoreTable_2__hOO(AbSqlTableUtil__s_getInstance_0(), l_billingAddressesEntity, BillingAddressHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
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
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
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
func BillingAddressHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_6cd32521ebb8, "Backup Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hO(AbSqlTableUtil__s_getInstance_0(), BillingAddressesEntity__new_1(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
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
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
func BillingAddressHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_c506d5a35c08, "Successfully Added Billing Address")
		_ = l_success
		jm_add_1__hO(jm_getInstance_1__hS(BillingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))), BillingAddressHelper__uget_streetAddress(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_81b54e953c40, "add()"))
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
		var l_error int64 = jr_literal(&jls_b2d41a6df25d, "Failed to add Billing Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_81b54e953c40, "add()"), l_e)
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
func BillingAddressHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_52418ad4ba68, "Successfully Updated Billing Address")
		_ = l_success
		jm_update_1__hO(jm_getInstance_1__hS(BillingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))), BillingAddressHelper__uget_streetAddress(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), jr_literal(&jls_94e26127adee, "Successfull update of a user Billing Address table"), this, jr_literal(&jls_50014ca3a348, "update()"))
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
		var l_error int64 = jr_literal(&jls_49e2de40930b, "Failed update of a User Billing Address Table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
func BillingAddressHelper__m_setToShippingAddress_0(this int64) int64 {
	for {
		var l_shippingAddressesEntityFactory int64 = ShippingAddressesEntityFactory__s_getInstance_0()
		_ = l_shippingAddressesEntityFactory
		if (jexc != 0) {
			break
		}
		var l_streetAddress int64 = jm_getDefault_0(jm_getInstance_1__hS(l_shippingAddressesEntityFactory, jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))))
		_ = l_streetAddress
		if (jexc != 0) {
			break
		}
		if jt(jb((l_streetAddress != 0))) {
			jm_add_1__hO(jm_getInstance_1__hS(l_shippingAddressesEntityFactory, jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))), l_streetAddress)
			if (jexc != 0) {
				break
			}
		} else {
			return jr_literal(&jls_f8c50db26c7a, "No Shipping Address")
		}
		return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_c382da7115b8, "Failed to Set Billing address to Shipping Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_4ade9acc4936, "setToShippingAddress()"), l_e)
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
func BillingAddressHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_19057bf556e7, "Successfully Removed Billing Address")
		_ = l_success
		jm_remove_1__hO(jm_getInstance_1__hS(BillingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))), Integer__new_1(jm_getId_0(BillingAddressHelper__uget_streetAddress(this))))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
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
		var l_error int64 = jr_literal(&jls_ed9580c12c9a, "Failed to remove Billing Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
func BillingAddressHelper__m_set_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_1f212e80d8fc, "Successfully Set Billing Address")
		_ = l_success
		jm_setDefault_1__hS(jm_getInstance_1__hS(BillingAddressesEntityFactory__s_getInstance_0(), jm_getUserName_0(BillingAddressHelper__uget_weblisketSession(this))), jm_getId_0(BillingAddressHelper__uget_streetAddress(this)))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BillingAddressHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_e5bd456ecf58, "set()"))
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
		var l_error int64 = jr_literal(&jls_6858ed26cda4, "Failed to set billing Address")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressHelper__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressHelper__uget_commonStrings(this)), this, jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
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
var jls_c506d5a35c08 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_b2d41a6df25d int64 = 0
var jls_52418ad4ba68 int64 = 0
var jls_94e26127adee int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_49e2de40930b int64 = 0
var jls_f8c50db26c7a int64 = 0
var jls_c382da7115b8 int64 = 0
var jls_4ade9acc4936 int64 = 0
var jls_19057bf556e7 int64 = 0
var jls_096090baca91 int64 = 0
var jls_ed9580c12c9a int64 = 0
var jls_1f212e80d8fc int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_6858ed26cda4 int64 = 0

