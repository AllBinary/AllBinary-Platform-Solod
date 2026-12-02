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
// jpackage org.allbinary.data.tables.user.commerce.inventory.order
// jclass OrderHistoryEntity extends AbSqlBean implements OrderHistoryEntityInterface
// jfield OrderHistoryEntity logUtil tableName
var OrderHistoryEntity__sinit int64 = 0
func OrderHistoryEntity__clinit() int64 {
	if (OrderHistoryEntity__sinit != 0) {
		return 0
	}
	OrderHistoryEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func OrderHistoryEntity__initFields(this int64) int64 {
	OrderHistoryEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OrderHistoryEntity__uset_tableName(this, jr_literal(&jls_8a8e9b07df8c, "orderhistory"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, HistoryDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	OrderHistoryEntity__initFields(this)
	jm_setTableName_1__hS(this, OrderHistoryEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryEntity__new_0() int64 {
	OrderHistoryEntity__clinit()
	var this int64 = jnew(jcid_OrderHistoryEntity, jsize_OrderHistoryEntity)
	_ = this
	OrderHistoryEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryEntity__m_insert_2__pSO(this int64, p_userName int64, p_order int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_order int64 = p_order
	_ = l_order
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	for {
		var l_paymentInterface int64 = jm_getDefault_1__hS(PaymentEntity__new_0(), l_userName)
		_ = l_paymentInterface
		if (jexc != 0) {
			break
		}
		var l_billingAddress int64 = jm_getDefault_0(BillingAddressesEntity__new_1(l_userName))
		_ = l_billingAddress
		if (jexc != 0) {
			break
		}
		var l_shippingAddress int64 = jm_getDefault_0(ShippingAddressesEntity__new_1(l_userName))
		_ = l_shippingAddress
		if (jexc != 0) {
			break
		}
		var l_abeClientInformation int64 = ServiceClientInformationInterfaceFactory__s_getInstance_0()
		_ = l_abeClientInformation
		if (jexc != 0) {
			break
		}
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(l_order))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_shippingInterface int64 = jm_getShippingInterface_1__hS(ShippingMethods__new_2(l_abeClientInformation, l_storeFrontInterface), jm_getShippingMethod_0(l_order))
		_ = l_shippingInterface
		if (jexc != 0) {
			break
		}
		var l_shippingCost int64 = jm_getCost_1__hO(l_shippingInterface, l_order)
		_ = l_shippingCost
		if (jexc != 0) {
			break
		}
		var l_basketInterface int64 = jm_getBasket_0(l_order)
		_ = l_basketInterface
		if (jexc != 0) {
			break
		}
		var l_subTotal int64 = jm_getSubTotal_0(l_basketInterface)
		_ = l_subTotal
		if (jexc != 0) {
			break
		}
		var l_taxRate int64 = jm_getTaxRate_2__hOO(jm_getInstance_2__hOO(TaxFactory__s_getInstance_0(), l_abeClientInformation, l_storeFrontInterface), l_shippingAddress, l_storeFrontInterface)
		_ = l_taxRate
		if (jexc != 0) {
			break
		}
		var l_tax int64 = Money__new_0()
		_ = l_tax
		if (jexc != 0) {
			break
		}
		var l_total int64 = Money__new_0()
		_ = l_total
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_total, jm_toString_0(l_shippingCost))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_total, jm_toString_0(l_subTotal))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_tax, jm_toString_0(l_total))
		if (jexc != 0) {
			break
		}
		jm_multiply_1__hO(l_tax, l_taxRate)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_total, jm_toString_0(l_tax))
		if (jexc != 0) {
			break
		}
		var l_empty int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		_ = l_empty
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getNext_0(OrderHistoryIdGenerator__new_0()))
		if (jexc != 0) {
			break
		}
		var l_ZERO int64 = jgetf_ZERO_STRING(TableDataFactory__s_getInstance_0())
		_ = l_ZERO
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getId_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_userName)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getStoreName_0(l_order))
		if (jexc != 0) {
			break
		}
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
		jm_add_1__hS(l_vector, l_ZERO)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_time)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_ZERO)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_ZERO)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, OrderHistoryData__sget_PREPROCESSING())
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getPaymentMethod_0(l_order))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_paymentInterface != 0))) {
			jm_add_1__hS(l_vector, jm_getName_0(l_paymentInterface))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getType_0(l_paymentInterface))
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(l_vector, jm_getExpiration_0(l_paymentInterface))
			if (jexc != 0) {
				break
			}
			var l_random int64 = jm_nextInt_1__hI(Random__new_0(), SuperCrypt__sget_KEYMAX())
			_ = l_random
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(l_vector, jm_encrypt_1__hS(SuperCrypt__new_1(l_random), jm_getNumber_0(l_paymentInterface)))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_toString_0(Integer__new_1(l_random)))
			if (jexc != 0) {
				break
			}
		} else {
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_ZERO)
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_billingAddress != 0))) {
			jm_add_1__hS(l_vector, jm_getName_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getStreet_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCity_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getState_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCode_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCountry_0(l_billingAddress))
			if (jexc != 0) {
				break
			}
		} else {
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_shippingAddress != 0))) {
			jm_add_1__hS(l_vector, jm_getName_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getStreet_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCity_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getState_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCode_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, jm_getCountry_0(l_shippingAddress))
			if (jexc != 0) {
				break
			}
		} else {
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_vector, l_empty)
			if (jexc != 0) {
				break
			}
		}
		jm_add_1__hS(l_vector, jm_getShippingMethod_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(l_subTotal))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(l_shippingCost))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(l_tax))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(l_total))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getSpecial_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getUserComments_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getUserCancelComments_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getStoreComments_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getStoreCancelComments_0(l_order))
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(this, l_vector)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(OrderHistoryEntity__uget_logUtil(this), jgetf_SUCCESS(OrderHistoryEntity__uget_commonStrings(this)), this, OrderHistoryEntity__uget_INSERT(this))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOUU(OrderHistoryEntity__uget_logUtil(this), jr_concat(jr_literal(&jls_8ea5d0009079, "Command Failed: "), jr_strOf(l_vector)), this, OrderHistoryEntity__uget_INSERT(this), l_e)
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
func OrderHistoryEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(OrderHistoryEntity__uget_logUtil(this), jgetf_SUCCESS(OrderHistoryEntity__uget_commonStrings(this)), this, OrderHistoryEntity__uget_INSERT(this))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOUU(OrderHistoryEntity__uget_logUtil(this), jgetf_FAILURE(OrderHistoryEntity__uget_commonStrings(this)), this, OrderHistoryEntity__uget_INSERT(this), l_e)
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
func OrderHistoryEntity__m_setStatus_2__pSS(this int64, p_orderId int64, p_status int64) int64 {
	var l_orderId int64 = p_orderId
	_ = l_orderId
	var l_status int64 = p_status
	_ = l_status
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
		var l_updateHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_updateHashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_updateHashMap, OrderHistoryData__sget_STATUS(), l_status)
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_CANCELLED()) == 0))) {
			jm_put_2__hSS(l_updateHashMap, OrderHistoryData__sget_CANCELDATE(), l_time)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_SHIPPED()) == 0))) {
			jm_put_2__hSS(l_updateHashMap, OrderHistoryData__sget_SHIPPEDDATE(), l_time)
			if (jexc != 0) {
				break
			}
		}
		AbSqlBean__m_updateWhere_3__hSSO(this, OrderData__sget_ID(), l_orderId, l_updateHashMap)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryEntity__uget_logUtil(this), jgetf_FAILURE(OrderHistoryEntity__uget_commonStrings(this)), this, jr_literal(&jls_b110efb61fc2, "setStatus"), l_e)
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
func OrderHistoryEntity__m_setPaymentMethod_2__pSS(this int64, p_orderId int64, p_paymentMethod int64) int64 {
	var l_orderId int64 = p_orderId
	_ = l_orderId
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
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
		var l_updateHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_updateHashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_updateHashMap, PaymentData__sget_METHOD(), l_paymentMethod)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_updateHashMap, OrderHistoryData__sget_TRANSDATE(), l_time)
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_updateWhere_3__hSSO(this, OrderData__sget_ID(), l_orderId, l_updateHashMap)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryEntity__uget_logUtil(this), jgetf_FAILURE(OrderHistoryEntity__uget_commonStrings(this)), this, jr_literal(&jls_dd4f7c646584, "setPaymentMethod"), l_e)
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
func OrderHistoryEntity__m_getStoreOrders_1__pO(this int64, p_storeFrontInterface int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	var l_orderReviewVector int64 = BasicArrayListD__new_0()
	_ = l_orderReviewVector
	if (jexc != 0) {
		return 0
	}
	var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_whereHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_whereHashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()), jm_getName_0(l_storeFrontInterface))
	if (jexc != 0) {
		return 0
	}
	var l_orderHashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_whereHashMap)
	_ = l_orderHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_orderHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N86272 bool = true
		_ = jfirst_N86272
		for {
			if (!jfirst_N86272) {
				l_i = ji((l_i + 1))
			}
			jfirst_N86272 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_orderReviewHashMap int64 = jm_get_1__hI(l_orderHashMapVector, l_i)
			_ = l_orderReviewHashMap
			if (jexc != 0) {
				break
			}
			var l_orderReview int64 = OrderHistory__new_2(Basket__new_0(), l_orderReviewHashMap)
			_ = l_orderReview
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_orderReviewVector, l_orderReview)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_orderReviewVector
	return 0
	return 0
}
func OrderHistoryEntity__m_getOrders_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_orderReviewVector int64 = BasicArrayListD__new_0()
	_ = l_orderReviewVector
	if (jexc != 0) {
		return 0
	}
	var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_whereHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_whereHashMap, UserData__sget_USERNAME(), l_userName)
	if (jexc != 0) {
		return 0
	}
	var l_orderHashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_whereHashMap)
	_ = l_orderHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_orderHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N86814 bool = true
		_ = jfirst_N86814
		for {
			if (!jfirst_N86814) {
				l_index = ji((l_index + 1))
			}
			jfirst_N86814 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_orderReviewHashMap int64 = jm_get_1__hI(l_orderHashMapVector, l_index)
			_ = l_orderReviewHashMap
			if (jexc != 0) {
				break
			}
			var l_orderReview int64 = OrderHistory__new_2(Basket__new_0(), l_orderReviewHashMap)
			_ = l_orderReview
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_orderReviewVector, l_orderReview)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_orderReviewVector
	return 0
	return 0
}
func OrderHistoryEntity__m_getOrders_3__pSSS(this int64, p_status int64, p_fromDate int64, p_toDate int64) int64 {
	var l_status int64 = p_status
	_ = l_status
	var l_fromDate int64 = p_fromDate
	_ = l_fromDate
	var l_toDate int64 = p_toDate
	_ = l_toDate
	var l_orderReviewVector int64 = BasicArrayListD__new_0()
	_ = l_orderReviewVector
	if (jexc != 0) {
		return 0
	}
	var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_whereHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_whereHashMap, OrderHistoryData__sget_STATUS(), l_status)
	if (jexc != 0) {
		return 0
	}
	var l_orderHashMapVector int64 = AbSqlBean__m_getRowsWhereBetween_4__hOSSS(this, l_whereHashMap, OrderHistoryData__sget_ORDERDATE(), l_fromDate, l_toDate)
	_ = l_orderHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_orderHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N87384 bool = true
		_ = jfirst_N87384
		for {
			if (!jfirst_N87384) {
				l_index = ji((l_index + 1))
			}
			jfirst_N87384 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_orderReviewHashMap int64 = jm_get_1__hI(l_orderHashMapVector, l_index)
			_ = l_orderReviewHashMap
			if (jexc != 0) {
				break
			}
			var l_orderReview int64 = OrderHistory__new_2(Basket__new_0(), l_orderReviewHashMap)
			_ = l_orderReview
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_orderReviewVector, l_orderReview)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_orderReviewVector
	return 0
	return 0
}
func OrderHistoryEntity__m_getOrders_2__pSS(this int64, p_fromDate int64, p_toDate int64) int64 {
	var l_fromDate int64 = p_fromDate
	_ = l_fromDate
	var l_toDate int64 = p_toDate
	_ = l_toDate
	var l_orderReviewVector int64 = BasicArrayListD__new_0()
	_ = l_orderReviewVector
	if (jexc != 0) {
		return 0
	}
	var l_orderHashMapVector int64 = AbSqlBean__m_getRowsWhereBetween_3__hSSS(this, OrderHistoryData__sget_ORDERDATE(), l_fromDate, l_toDate)
	_ = l_orderHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_orderHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N87882 bool = true
		_ = jfirst_N87882
		for {
			if (!jfirst_N87882) {
				l_index = ji((l_index + 1))
			}
			jfirst_N87882 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_orderReviewHashMap int64 = jm_get_1__hI(l_orderHashMapVector, l_index)
			_ = l_orderReviewHashMap
			if (jexc != 0) {
				break
			}
			var l_orderReview int64 = OrderHistory__new_2(Basket__new_0(), l_orderReviewHashMap)
			_ = l_orderReview
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_orderReviewVector, l_orderReview)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_orderReviewVector
	return 0
	return 0
}
func OrderHistoryEntity__m_getOrder_1__pS(this int64, p_id int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_whereHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_whereHashMap, OrderData__sget_ID(), l_id)
	if (jexc != 0) {
		return 0
	}
	var l_orderReviewHashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_whereHashMap)
	_ = l_orderReviewHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_orderReviewHashMap != 0))) {
		var l_orderHistory int64 = OrderHistory__new_2(Basket__new_0(), l_orderReviewHashMap)
		_ = l_orderHistory
		if (jexc != 0) {
			return 0
		}
		return l_orderHistory
	} else {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryEntity__m_createTableStatement_0(this int64) int64 {
	var l_entryData int64 = EntryData__s_getInstance_0()
	_ = l_entryData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ba6d701d5b97, "CREATE TABLE "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b7eb58f76abd, " ("))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_ID(l_entryData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderData__sget_ID())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UserData__sget_USERNAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_SHIPPEDDATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_935f6d3b4c24, " BIGINT(19) UNSIGNED ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_ORDERDATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_TRANSDATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_935f6d3b4c24, " BIGINT(19) UNSIGNED ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_CANCELDATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_935f6d3b4c24, " BIGINT(19) UNSIGNED ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_STATUS())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_METHOD())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_18bfe4c0966d, " VARCHAR(255) ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_TYPE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_18bfe4c0966d, " VARCHAR(255) ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_EXPIRATION())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_18bfe4c0966d, " VARCHAR(255) ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_NUMBER())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_18bfe4c0966d, " VARCHAR(255) ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_ENCRYPTION(l_entryData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_935f6d3b4c24, " BIGINT(19) UNSIGNED ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_STREET())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_CITY())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_STATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_CODE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, BillingAddressData__sget_COUNTRY())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_STREET())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_CITY())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_STATE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_CODE())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingAddressData__sget_COUNTRY())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, ShippingMethodData__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_SUBTOTAL())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_SHIPPINGCOST())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, OrderHistoryData__sget_TAX())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderHistoryData__sget_TOTAL())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SPECIAL(l_entryData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_18bfe4c0966d, " VARCHAR(255) ,"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderData__sget_CUSTOMERCOMMENT())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderData__sget_CUSTOMERCANCELCOMMENT())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderData__sget_STORECOMMENT())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, OrderData__sget_STORECANCELCOMMENT())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(OrderHistoryEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cb4b2b6cc1cf, "PRIMARY KEY("))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_ID(l_entryData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a05b8c6ef11f, ") )"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func OrderHistoryEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func OrderHistoryEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func OrderHistoryEntity__m_update_2__pOO(this int64, p_whereHashMap int64, p_orderHashMap int64) int64 {
	var l_whereHashMap int64 = p_whereHashMap
	_ = l_whereHashMap
	var l_orderHashMap int64 = p_orderHashMap
	_ = l_orderHashMap
	for {
		OrderHistoryEntity__u_updateWhere_2__hOO(this, l_whereHashMap, l_orderHashMap)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
var jls_8a8e9b07df8c int64 = 0
var jls_8ea5d0009079 int64 = 0
var jls_b110efb61fc2 int64 = 0
var jls_dd4f7c646584 int64 = 0
var jls_ba6d701d5b97 int64 = 0
var jls_b7eb58f76abd int64 = 0
var jls_935f6d3b4c24 int64 = 0
var jls_18bfe4c0966d int64 = 0
var jls_cb4b2b6cc1cf int64 = 0
var jls_a05b8c6ef11f int64 = 0

