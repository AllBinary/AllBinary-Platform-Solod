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
// jpackage org.allbinary.business.user.commerce.inventory.order
// jclass OrderHistoryFactory extends Object
// jfield OrderHistoryFactory logUtil
var OrderHistoryFactory__sinit int64 = 0
func OrderHistoryFactory__clinit() int64 {
	if (OrderHistoryFactory__sinit != 0) {
		return 0
	}
	OrderHistoryFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func OrderHistoryFactory__initFields(this int64) int64 {
	OrderHistoryFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryFactory__initFields(this)
	return 0
	return 0
}
func OrderHistoryFactory__new_0() int64 {
	OrderHistoryFactory__clinit()
	var this int64 = jnew(jcid_OrderHistoryFactory, jsize_OrderHistoryFactory)
	_ = this
	OrderHistoryFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryFactory__s_getInstance_1__pS(p_id int64) int64 {
	OrderHistoryFactory__clinit()
	var l_id int64 = p_id
	_ = l_id
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_orderHistoryEntityInterface int64 = OrderHistoryEntity__new_0()
		_ = l_orderHistoryEntityInterface
		if (jexc != 0) {
			break
		}
		return jm_getOrder_1__hS(l_orderHistoryEntityInterface, l_id)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_5783b37d8148, "OrderHistoryFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_5783b37d8148 int64 = 0

