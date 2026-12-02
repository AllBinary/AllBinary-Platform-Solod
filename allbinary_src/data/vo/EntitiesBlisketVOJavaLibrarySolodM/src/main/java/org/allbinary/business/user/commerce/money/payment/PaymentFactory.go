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
// jpackage org.allbinary.business.user.commerce.money.payment
// jclass PaymentFactory extends Object
var PaymentFactory__sinit int64 = 0
func PaymentFactory__clinit() int64 {
	if (PaymentFactory__sinit != 0) {
		return 0
	}
	PaymentFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentFactory__initFields(this)
	return 0
	return 0
}
func PaymentFactory__new_0() int64 {
	PaymentFactory__clinit()
	var this int64 = jnew(jcid_PaymentFactory, jsize_PaymentFactory)
	_ = this
	PaymentFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentFactory__s_getInstance_1__pO(p_request int64) int64 {
	PaymentFactory__clinit()
	var l_request int64 = p_request
	_ = l_request
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return Payment__new_1(l_request)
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
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_2feb267f6f46, "PaymentFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_2feb267f6f46 int64 = 0

