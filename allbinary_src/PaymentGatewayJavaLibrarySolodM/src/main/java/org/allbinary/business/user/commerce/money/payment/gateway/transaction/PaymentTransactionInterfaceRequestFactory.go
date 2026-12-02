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
// jpackage org.allbinary.business.user.commerce.money.payment.gateway.transaction
// jclass PaymentTransactionInterfaceRequestFactory extends Object
// jfield PaymentTransactionInterfaceRequestFactory logUtil commonStrings
var PaymentTransactionInterfaceRequestFactory__sinit int64 = 0
var PaymentTransactionInterfaceRequestFactory__sv_instance int64 = 0
func PaymentTransactionInterfaceRequestFactory__sget_instance() int64 {
	PaymentTransactionInterfaceRequestFactory__clinit()
	return PaymentTransactionInterfaceRequestFactory__sv_instance
	return 0
}
func PaymentTransactionInterfaceRequestFactory__sset_instance(v int64) int64 {
	PaymentTransactionInterfaceRequestFactory__clinit()
	PaymentTransactionInterfaceRequestFactory__sv_instance = v
	return v
	return 0
}
func PaymentTransactionInterfaceRequestFactory__clinit() int64 {
	if (PaymentTransactionInterfaceRequestFactory__sinit != 0) {
		return 0
	}
	PaymentTransactionInterfaceRequestFactory__sinit = 1
	Object__clinit()
	PaymentTransactionInterfaceRequestFactory__sv_instance = PaymentTransactionInterfaceRequestFactory__new_0()
	return 0
	return 0
}
func PaymentTransactionInterfaceRequestFactory__initFields(this int64) int64 {
	PaymentTransactionInterfaceRequestFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionInterfaceRequestFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTransactionInterfaceRequestFactory__s_getInstance_0() int64 {
	PaymentTransactionInterfaceRequestFactory__clinit()
	return PaymentTransactionInterfaceRequestFactory__sget_instance()
	return 0
	return 0
}
func PaymentTransactionInterfaceRequestFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionInterfaceRequestFactory__initFields(this)
	return 0
	return 0
}
func PaymentTransactionInterfaceRequestFactory__new_0() int64 {
	PaymentTransactionInterfaceRequestFactory__clinit()
	var this int64 = jnew(jcid_PaymentTransactionInterfaceRequestFactory, jsize_PaymentTransactionInterfaceRequestFactory)
	_ = this
	PaymentTransactionInterfaceRequestFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTransactionInterfaceRequestFactory__m_getInstance_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	for {
		var l_httpTransformInfoInterface int64 = l_transformInfoInterface
		_ = l_httpTransformInfoInterface
		var l_pageContext int64 = jm_getPageContext_0(l_httpTransformInfoInterface)
		_ = l_pageContext
		if (jexc != 0) {
			break
		}
		var l_httpServletRequest int64 = jm_getRequest_0(l_pageContext)
		_ = l_httpServletRequest
		if (jexc != 0) {
			break
		}
		var l_command int64 = jm_getParameter_1__hS(l_httpServletRequest, GLOBALS2__sget_ADMINCOMMAND())
		_ = l_command
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((l_command != 0))) && jt(jb((jm_compareTo_1__hS(l_command, GLOBALS2__sget_AUTHORIZEFORMEVALBODYONERROR()) == 0)))))) {
			return jm_generateFromTestData_1__hO(this, l_transformInfoInterface)
		} else {
			var l_propertiesHashMap int64 = jm_getPropertiesHashMap_0(l_httpTransformInfoInterface)
			_ = l_propertiesHashMap
			if (jexc != 0) {
				break
			}
			var l_weblisketSession int64 = WeblisketSession__new_2(l_propertiesHashMap, l_pageContext)
			_ = l_weblisketSession
			if (jexc != 0) {
				break
			}
			var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(l_weblisketSession))
			_ = l_storeFrontInterface
			if (jexc != 0) {
				break
			}
			var l_order int64 = jm_getOrder_0(l_weblisketSession)
			_ = l_order
			if (jexc != 0) {
				break
			}
			var l_orderId int64 = jm_getId_0(l_order)
			_ = l_orderId
			if (jexc != 0) {
				break
			}
			var l_orderHistoryEntityInterface int64 = OrderHistoryEntityFactory__s_getInstance_0()
			_ = l_orderHistoryEntityInterface
			if (jexc != 0) {
				break
			}
			var l_orderReview int64 = jm_getOrder_1__hS(l_orderHistoryEntityInterface, l_orderId)
			_ = l_orderReview
			if (jexc != 0) {
				break
			}
			var l_orderPaymentInfo int64 = jm_getPaymentInfo_0(l_orderReview)
			_ = l_orderPaymentInfo
			if (jexc != 0) {
				break
			}
			jm_setTransactionType_1__hS(l_orderPaymentInfo, jm_toString_0(jgetf_SALE(TransactionTypeFactory__s_getInstance_0())))
			if (jexc != 0) {
				break
			}
			jm_setTenderType_1__hS(l_orderPaymentInfo, jm_toString_0(jgetf_CREDITCARD(TenderTypeFactory__s_getInstance_0())))
			if (jexc != 0) {
				break
			}
			jm_setPaymentInfo_1__hO(l_orderReview, l_orderPaymentInfo)
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(PaymentTransactionInterfaceRequestFactory__uget_logUtil(this), jm_getId_0(l_orderReview), this, jr_literal(&jls_cc1982662a67, "getPaymentTransactionInterface()"))
				if (jexc != 0) {
					break
				}
			}
			var l_paymentTransactionInterface int64 = jm_getInstance_1__hO(PaymentTransactionInterfaceFactory__s_getInstance_0(), l_orderReview)
			_ = l_paymentTransactionInterface
			if (jexc != 0) {
				break
			}
			return l_paymentTransactionInterface
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentTransactionInterfaceRequestFactory__uget_logUtil(this), jgetf_EXCEPTION(PaymentTransactionInterfaceRequestFactory__uget_commonStrings(this)), this, jr_literal(&jls_cc1982662a67, "getPaymentTransactionInterface()"), l_e)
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
func PaymentTransactionInterfaceRequestFactory__m_generateFromTestData_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	for {
		var l_httpTransformInfoInterface int64 = l_transformInfoInterface
		_ = l_httpTransformInfoInterface
		var l_propertiesHashMap int64 = jm_getPropertiesHashMap_0(l_httpTransformInfoInterface)
		_ = l_propertiesHashMap
		if (jexc != 0) {
			break
		}
		var l_pageContext int64 = jm_getPageContext_0(l_httpTransformInfoInterface)
		_ = l_pageContext
		if (jexc != 0) {
			break
		}
		var l_weblisketSession int64 = WeblisketSession__new_2(l_propertiesHashMap, l_pageContext)
		_ = l_weblisketSession
		if (jexc != 0) {
			break
		}
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(l_weblisketSession))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_httpServletRequest int64 = jm_getRequest_0(l_pageContext)
		_ = l_httpServletRequest
		if (jexc != 0) {
			break
		}
		var l_gatewayName int64 = jm_getPaymentMethod_0(l_weblisketSession)
		_ = l_gatewayName
		if (jexc != 0) {
			break
		}
		if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_gatewayName)) {
			l_gatewayName = jm_getParameter_1__hS(l_httpServletRequest, jm_toString_0(PaymentGatewayData__sget_NAME()))
			if (jexc != 0) {
				break
			}
		}
		var l_transactionType int64 = jm_getParameter_1__hS(l_httpServletRequest, PaymentData__sget_TRANSACTIONTYPE())
		_ = l_transactionType
		if (jexc != 0) {
			break
		}
		var l_tenderType int64 = jm_getParameter_1__hS(l_httpServletRequest, PaymentData__sget_TENDERTYPE())
		_ = l_tenderType
		if (jexc != 0) {
			break
		}
		var l_payment int64 = Payment__new_0()
		_ = l_payment
		if (jexc != 0) {
			break
		}
		jm_setTransactionType_1__hS(l_payment, l_transactionType)
		if (jexc != 0) {
			break
		}
		jm_setTenderType_1__hS(l_payment, l_tenderType)
		if (jexc != 0) {
			break
		}
		var l_orderReview int64 = OrderHistory__new_1(Basket__new_0())
		_ = l_orderReview
		if (jexc != 0) {
			break
		}
		jm_setStoreName_1__hS(l_orderReview, jm_getName_0(l_storeFrontInterface))
		if (jexc != 0) {
			break
		}
		jm_setPaymentMethod_1__hS(l_orderReview, l_gatewayName)
		if (jexc != 0) {
			break
		}
		jm_setUserName_1__hS(l_orderReview, jr_literal(&jls_fa0f2235fd10, "testing"))
		if (jexc != 0) {
			break
		}
		var l_orderId int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_0ea9ce500946, "orderNumber"))
		_ = l_orderId
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((l_orderId == 0))) || jt(jb((jm_compareTo_1__hS(l_orderId, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) == 0)))))) {
			l_orderId = jm_getNext_0(OrderIdGenerator__new_0())
			if (jexc != 0) {
				break
			}
			jm_setId_1__hS(l_orderReview, l_orderId)
			if (jexc != 0) {
				break
			}
			var l_account int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_0daf70db48e0, "account"))
			_ = l_account
			if (jexc != 0) {
				break
			}
			var l_expirationDate int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_c9a0d66d04e8, "expirationDate"))
			_ = l_expirationDate
			if (jexc != 0) {
				break
			}
			var l_checkNumber int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_ec6a8020f98f, "checkNumber"))
			_ = l_checkNumber
			if (jexc != 0) {
				break
			}
			var l_driversLicense int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_71c1e05f91c0, "driversLicense"))
			_ = l_driversLicense
			if (jexc != 0) {
				break
			}
			var l_magneticInkCheckReader int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_a27a973153ce, "magneticInkCheckReader"))
			_ = l_magneticInkCheckReader
			if (jexc != 0) {
				break
			}
			var l_aba int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_57a96942dc06, "aba"))
			_ = l_aba
			if (jexc != 0) {
				break
			}
			var l_accountType int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_759b6ed38c16, "accountType"))
			_ = l_accountType
			if (jexc != 0) {
				break
			}
			var l_name int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_984fecde60a1, "name"))
			_ = l_name
			if (jexc != 0) {
				break
			}
			jm_setName_1__hS(l_payment, l_name)
			if (jexc != 0) {
				break
			}
			jm_setNumber_1__hS(l_payment, l_account)
			if (jexc != 0) {
				break
			}
			jm_setExpiration_1__hS(l_payment, l_expirationDate)
			if (jexc != 0) {
				break
			}
			jm_setCheckNumber_1__hS(l_payment, l_checkNumber)
			if (jexc != 0) {
				break
			}
			jm_setDriversLicense_1__hS(l_payment, l_driversLicense)
			if (jexc != 0) {
				break
			}
			jm_setMagneticInkCheckReader_1__hS(l_payment, l_magneticInkCheckReader)
			if (jexc != 0) {
				break
			}
			jm_setAba_1__hS(l_payment, l_aba)
			if (jexc != 0) {
				break
			}
			jm_setAccountType_1__hS(l_payment, l_accountType)
			if (jexc != 0) {
				break
			}
			var l_street int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_4c26cbe78565, "street"))
			_ = l_street
			if (jexc != 0) {
				break
			}
			var l_city int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_0385322f237f, "city"))
			_ = l_city
			if (jexc != 0) {
				break
			}
			var l_state int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_ee87f51c145e, "state"))
			_ = l_state
			if (jexc != 0) {
				break
			}
			var l_zip int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_fd9a3f80a42a, "zip"))
			_ = l_zip
			if (jexc != 0) {
				break
			}
			var l_streetAddress int64 = StreetAddress__new_0()
			_ = l_streetAddress
			if (jexc != 0) {
				break
			}
			jm_setName_1__hS(l_streetAddress, l_name)
			if (jexc != 0) {
				break
			}
			jm_setStreet_1__hS(l_streetAddress, l_street)
			if (jexc != 0) {
				break
			}
			jm_setCity_1__hS(l_streetAddress, l_city)
			if (jexc != 0) {
				break
			}
			jm_setState_1__hS(l_streetAddress, l_state)
			if (jexc != 0) {
				break
			}
			jm_setCode_1__hS(l_streetAddress, l_zip)
			if (jexc != 0) {
				break
			}
			var l_email int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_3c3c72fe2122, "email"))
			_ = l_email
			if (jexc != 0) {
				break
			}
			var l_amount int64 = jm_getParameter_1__hS(l_httpServletRequest, jr_literal(&jls_140df888363b, "amount"))
			_ = l_amount
			if (jexc != 0) {
				break
			}
			jm_setTotal_1__hO(l_orderReview, Money__new_1(l_amount))
			if (jexc != 0) {
				break
			}
			jm_setBillingAddress_1__hO(l_orderReview, l_streetAddress)
			if (jexc != 0) {
				break
			}
		} else {
			jm_setId_1__hS(l_orderReview, l_orderId)
			if (jexc != 0) {
				break
			}
		}
		jm_setPaymentInfo_1__hO(l_orderReview, l_payment)
		if (jexc != 0) {
			break
		}
		var l_paymentTransactionInterface int64 = jm_getInstance_1__hO(PaymentTransactionInterfaceFactory__s_getInstance_0(), l_orderReview)
		_ = l_paymentTransactionInterface
		if (jexc != 0) {
			break
		}
		return l_paymentTransactionInterface
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentTransactionInterfaceRequestFactory__uget_logUtil(this), jgetf_EXCEPTION(PaymentTransactionInterfaceRequestFactory__uget_commonStrings(this)), this, jr_literal(&jls_7de447f13138, "generatePaymentTransactionInterfaceFromTestData()"), l_e)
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
var jls_cc1982662a67 int64 = 0
var jls_fa0f2235fd10 int64 = 0
var jls_0ea9ce500946 int64 = 0
var jls_0daf70db48e0 int64 = 0
var jls_c9a0d66d04e8 int64 = 0
var jls_ec6a8020f98f int64 = 0
var jls_71c1e05f91c0 int64 = 0
var jls_a27a973153ce int64 = 0
var jls_57a96942dc06 int64 = 0
var jls_759b6ed38c16 int64 = 0
var jls_984fecde60a1 int64 = 0
var jls_4c26cbe78565 int64 = 0
var jls_0385322f237f int64 = 0
var jls_ee87f51c145e int64 = 0
var jls_fd9a3f80a42a int64 = 0
var jls_3c3c72fe2122 int64 = 0
var jls_140df888363b int64 = 0
var jls_7de447f13138 int64 = 0

