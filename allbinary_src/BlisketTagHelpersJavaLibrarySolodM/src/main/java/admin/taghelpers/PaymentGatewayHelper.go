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
// jclass PaymentGatewayHelper extends BasicTable
// jfield PaymentGatewayHelper logUtil weblisketSession httpServletRequest portion
var PaymentGatewayHelper__sinit int64 = 0
func PaymentGatewayHelper__clinit() int64 {
	if (PaymentGatewayHelper__sinit != 0) {
		return 0
	}
	PaymentGatewayHelper__sinit = 1
	BasicTable__clinit()
	return 0
	return 0
}
func PaymentGatewayHelper__initFields(this int64) int64 {
	PaymentGatewayHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayHelper__initFields(this)
	for {
		PaymentGatewayHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
		if (jexc != 0) {
			break
		}
		PaymentGatewayHelper__uset_httpServletRequest(this, jm_getRequest_0(l_pageContext))
		if (jexc != 0) {
			break
		}
		PaymentGatewayHelper__uset_portion(this, Portion__new_1(l_hashMap))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(PaymentGatewayHelper__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
func PaymentGatewayHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	PaymentGatewayHelper__clinit()
	var this int64 = jnew(jcid_PaymentGatewayHelper, jsize_PaymentGatewayHelper)
	_ = this
	PaymentGatewayHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayHelper__m_insert_0(this int64) int64 {
	for {
		var l_paymentGatewayInterface int64 = jm_getInstance_1__hO(PaymentGatewayInterfaceFactory__new_0(), PaymentGatewayHelper__uget_httpServletRequest(this))
		_ = l_paymentGatewayInterface
		if (jexc != 0) {
			break
		}
		jm_setStoreName_1__hS(l_paymentGatewayInterface, jm_getStoreName_0(PaymentGatewayHelper__uget_weblisketSession(this)))
		if (jexc != 0) {
			break
		}
		jm_add_1__hO(PaymentGatewayEntityFactory__s_getInstance_0(), l_paymentGatewayInterface)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_f8448b92a52f, "Successfully Added New Payment Gateway")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
			if (jexc != 0) {
				break
			}
		}
		return jr_concat(l_success, jr_literal(&jls_679476d5723c, "<br/>"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_547e109086f5, "Failed to add")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_81b54e953c40, "add()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_274ebe8249e6, "<br>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayHelper__m_update_0(this int64) int64 {
	for {
		var l_paymentGatewayInterface int64 = jm_getInstance_1__hO(PaymentGatewayInterfaceFactory__new_0(), PaymentGatewayHelper__uget_httpServletRequest(this))
		_ = l_paymentGatewayInterface
		if (jexc != 0) {
			break
		}
		jm_setStoreName_1__hS(l_paymentGatewayInterface, jm_getStoreName_0(PaymentGatewayHelper__uget_weblisketSession(this)))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_caaedba584c5, "Gateway Name: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(l_paymentGatewayInterface))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_611d071cf024, " HashMap="))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_toHashMap_1__hZ(l_paymentGatewayInterface, 1)))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		jm_update_1__hO(PaymentGatewayEntityFactory__s_getInstance_0(), l_paymentGatewayInterface)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_c8441666fe39, "Successfully Updated Payment Gateway information")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		return jr_concat(l_success, jr_literal(&jls_679476d5723c, "<br/>"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_ba4b95e9ad68, "Failed to update payment gateway information")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_679476d5723c, "<br/>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_679476d5723c, "<br/>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayHelper__m_delete_0(this int64) int64 {
	for {
		var l_paymentGatewayInterface int64 = jm_getInstance_1__hO(PaymentGatewayInterfaceFactory__new_0(), PaymentGatewayHelper__uget_httpServletRequest(this))
		_ = l_paymentGatewayInterface
		if (jexc != 0) {
			break
		}
		jm_setStoreName_1__hS(l_paymentGatewayInterface, jm_getStoreName_0(PaymentGatewayHelper__uget_weblisketSession(this)))
		if (jexc != 0) {
			break
		}
		var l_storeName int64 = jm_getStoreName_0(l_paymentGatewayInterface)
		_ = l_storeName
		if (jexc != 0) {
			break
		}
		var l_gatewayName int64 = jm_getName_0(l_paymentGatewayInterface)
		_ = l_gatewayName
		if (jexc != 0) {
			break
		}
		jm_remove_2__hSU(PaymentGatewayEntityFactory__s_getInstance_0(), l_storeName, jm_get_1__hS(BasicPaymentTypeUtil__s_getInstance_0(), l_gatewayName))
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_efed2a5a2005, "Successfully Removed payment gateway where store name="))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_storeName)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9f2223f3171e, " and gateway name="))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_gatewayName)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jm_toString_0(l_stringBuffer)
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
			if (jexc != 0) {
				break
			}
		}
		return jr_concat(l_success, jr_literal(&jls_679476d5723c, "<br/>"))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_8a61622c9358, "Failed to remove payment gateway from table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa84faa12a82, "remove()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_679476d5723c, "<br/>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_dropTable_0(PaymentGatewayEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jgetf_DROP(PaymentGatewayHelper__uget_commonStrings(this)))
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
		var l_error int64 = jr_literal(&jls_a363887aab90, "Failed to drop payment transaction result table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jgetf_DROP(PaymentGatewayHelper__uget_commonStrings(this)), l_e)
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
func PaymentGatewayHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(PaymentGatewayEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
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
		var l_error int64 = jr_literal(&jls_617f81f882af, "Failed to create payment transaction result table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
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
func PaymentGatewayHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_restoreTable_2__hUO(AbSqlTableUtil__s_getInstance_0(), PaymentGatewayEntityFactory__s_getInstance_0(), PaymentGatewayHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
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
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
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
func PaymentGatewayHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hU(AbSqlTableUtil__s_getInstance_0(), PaymentGatewayEntityFactory__s_getInstance_0())
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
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
			jm_put_4__hSOSU(PaymentGatewayHelper__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
var jls_f8448b92a52f int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_679476d5723c int64 = 0
var jls_547e109086f5 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_274ebe8249e6 int64 = 0
var jls_65078d1a9ec5 int64 = 0
var jls_caaedba584c5 int64 = 0
var jls_611d071cf024 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_c8441666fe39 int64 = 0
var jls_ba4b95e9ad68 int64 = 0
var jls_efed2a5a2005 int64 = 0
var jls_9f2223f3171e int64 = 0
var jls_096090baca91 int64 = 0
var jls_8a61622c9358 int64 = 0
var jls_aa84faa12a82 int64 = 0
var jls_a363887aab90 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_617f81f882af int64 = 0
var jls_f06c9e679dc5 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0

