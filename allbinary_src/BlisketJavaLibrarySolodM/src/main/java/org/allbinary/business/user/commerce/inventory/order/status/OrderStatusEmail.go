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
// jpackage org.allbinary.business.user.commerce.inventory.order.status
// jclass OrderStatusEmail extends Object
// jfield OrderStatusEmail logUtil commonStrings abeClientInformation orderHistory storeFrontInterface user
var OrderStatusEmail__sinit int64 = 0
func OrderStatusEmail__clinit() int64 {
	if (OrderStatusEmail__sinit != 0) {
		return 0
	}
	OrderStatusEmail__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func OrderStatusEmail__initFields(this int64) int64 {
	OrderStatusEmail__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OrderStatusEmail__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderStatusEmail__init_2(this int64, p_abeClientInformation int64, p_orderHistory int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_orderHistory int64 = p_orderHistory
	_ = l_orderHistory
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderStatusEmail__initFields(this)
	OrderStatusEmail__uset_abeClientInformation(this, l_abeClientInformation)
	OrderStatusEmail__uset_orderHistory(this, l_orderHistory)
	var l_storeName int64 = jm_getStoreName_0(l_orderHistory)
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	OrderStatusEmail__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
	if (jexc != 0) {
		return 0
	}
	OrderStatusEmail__uset_user(this, jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(l_orderHistory)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderStatusEmail__new_2(p_abeClientInformation int64, p_orderHistory int64) int64 {
	OrderStatusEmail__clinit()
	var this int64 = jnew(jcid_OrderStatusEmail, jsize_OrderStatusEmail)
	_ = this
	OrderStatusEmail__init_2(this, p_abeClientInformation, p_orderHistory)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderStatusEmail__m_process_0(this int64) int64 {
	jm_notifyStoreAdmin_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_notifyUser_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderStatusEmail__m_notifyStoreAdmin_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderStatusEmail__uget_logUtil(this), jr_literal(&jls_6ccbb45f771e, "Order Email"), this, jr_literal(&jls_d150a2045589, "emailStoreAdmin"))
			if (jexc != 0) {
				break
			}
		}
		var l_adminEmailSubject int64 = jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), jm_getStatus_0(OrderStatusEmail__uget_orderHistory(this))), jr_literal(&jls_52e21af4dfda, " Attempt"))
		_ = l_adminEmailSubject
		if (jexc != 0) {
			break
		}
		var l_adminEmailTextBody int64 = jr_concat(jr_concat(jr_concat(jr_literal(&jls_5436b37fd36c, "Order attempt: "), jm_getId_0(OrderStatusEmail__uget_orderHistory(this))), jr_literal(&jls_818e4c1183dd, " Preprocessing by: ")), jm_getUserName_0(OrderStatusEmail__uget_user(this)))
		_ = l_adminEmailTextBody
		if (jexc != 0) {
			break
		}
		var l_adminBasicEmailInfo int64 = AdminEmailInfo__new_2(l_adminEmailSubject, l_adminEmailTextBody)
		_ = l_adminBasicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_storeAdminBasicEmailInfo int64 = StoreEmailInfo__new_3(OrderStatusEmail__uget_storeFrontInterface(this), l_adminEmailSubject, l_adminEmailTextBody)
		_ = l_storeAdminBasicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_storeAdminEmailInfo int64 = EmailInfo__new_1(l_storeAdminBasicEmailInfo)
		_ = l_storeAdminEmailInfo
		if (jexc != 0) {
			break
		}
		var l_adminEmailInfo int64 = EmailInfo__new_1(l_adminBasicEmailInfo)
		_ = l_adminEmailInfo
		if (jexc != 0) {
			break
		}
		var l_userEmailEventNameData int64 = UserEmailEventNameData__s_getInstance_1__hS(jm_getStatus_0(OrderStatusEmail__uget_orderHistory(this)))
		_ = l_userEmailEventNameData
		if (jexc != 0) {
			break
		}
		var l_adminUserEmailEventHandler int64 = jm_getInstance_2__hOO(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), OrderStatusEmail__uget_abeClientInformation(this), l_userEmailEventNameData)
		_ = l_adminUserEmailEventHandler
		if (jexc != 0) {
			break
		}
		var l_storeAdminUserEmailEventHandler int64 = jm_getInstance_3__hOOO(StoreAdminUserEmailEventHandlerSingletons__s_getInstance_0(), l_userEmailEventNameData, OrderStatusEmail__uget_abeClientInformation(this), OrderStatusEmail__uget_storeFrontInterface(this))
		_ = l_storeAdminUserEmailEventHandler
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hOO(l_storeAdminUserEmailEventHandler, l_userEmailEventNameData, l_storeAdminEmailInfo)
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hOO(l_adminUserEmailEventHandler, l_userEmailEventNameData, l_adminEmailInfo)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(OrderStatusEmail__uget_logUtil(this), jgetf_EXCEPTION(OrderStatusEmail__uget_commonStrings(this)), this, jr_literal(&jls_4a1f399867e6, "emailAdmin"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderStatusEmail__m_notifyUser_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderStatusEmail__uget_logUtil(this), jr_literal(&jls_abc6b40e87d1, "Email User"), this, jr_literal(&jls_91fc216dfe28, "notifyUser()"))
			if (jexc != 0) {
				break
			}
		}
		var l_subject int64 = jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), jm_getStatus_0(OrderStatusEmail__uget_orderHistory(this))), jr_literal(&jls_52e21af4dfda, " Attempt"))
		_ = l_subject
		if (jexc != 0) {
			break
		}
		var l_textBody int64 = jr_concat(jr_concat(jr_concat(jr_literal(&jls_5436b37fd36c, "Order attempt: "), jm_getId_0(OrderStatusEmail__uget_orderHistory(this))), jr_literal(&jls_818e4c1183dd, " Preprocessing by: ")), jm_getUserName_0(OrderStatusEmail__uget_user(this)))
		_ = l_textBody
		if (jexc != 0) {
			break
		}
		var l_basicEmailInfo int64 = StoreEmailInfo__new_3(OrderStatusEmail__uget_storeFrontInterface(this), l_subject, l_textBody)
		_ = l_basicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_emailInfo int64 = EmailInfo__new_1(l_basicEmailInfo)
		_ = l_emailInfo
		if (jexc != 0) {
			break
		}
		var l_userEmailEventNameData int64 = UserEmailEventNameData__s_getInstance_1__hS(jm_getStatus_0(OrderStatusEmail__uget_orderHistory(this)))
		_ = l_userEmailEventNameData
		if (jexc != 0) {
			break
		}
		var l_userEmailEventHandler int64 = jm_getInstance_3__hOOO(UserEmailEventHandlerSingletons__s_getInstance_0(), OrderStatusEmail__uget_abeClientInformation(this), l_userEmailEventNameData, OrderStatusEmail__uget_user(this))
		_ = l_userEmailEventHandler
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hOO(l_userEmailEventHandler, l_userEmailEventNameData, l_emailInfo)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(OrderStatusEmail__uget_logUtil(this), jgetf_EXCEPTION(OrderStatusEmail__uget_commonStrings(this)), this, jr_literal(&jls_9aaec752ad58, "notifyUser"), l_e)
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
var jls_6ccbb45f771e int64 = 0
var jls_d150a2045589 int64 = 0
var jls_d8b941f1d632 int64 = 0
var jls_52e21af4dfda int64 = 0
var jls_5436b37fd36c int64 = 0
var jls_818e4c1183dd int64 = 0
var jls_4a1f399867e6 int64 = 0
var jls_abc6b40e87d1 int64 = 0
var jls_91fc216dfe28 int64 = 0
var jls_9aaec752ad58 int64 = 0

