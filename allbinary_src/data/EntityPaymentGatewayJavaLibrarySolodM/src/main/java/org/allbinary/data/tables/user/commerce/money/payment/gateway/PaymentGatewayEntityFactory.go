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
// jpackage org.allbinary.data.tables.user.commerce.money.payment.gateway
// jclass PaymentGatewayEntityFactory extends Object
var PaymentGatewayEntityFactory__sinit int64 = 0
func PaymentGatewayEntityFactory__clinit() int64 {
	if (PaymentGatewayEntityFactory__sinit != 0) {
		return 0
	}
	PaymentGatewayEntityFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentGatewayEntityFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewayEntityFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayEntityFactory__initFields(this)
	return 0
	return 0
}
func PaymentGatewayEntityFactory__new_0() int64 {
	PaymentGatewayEntityFactory__clinit()
	var this int64 = jnew(jcid_PaymentGatewayEntityFactory, jsize_PaymentGatewayEntityFactory)
	_ = this
	PaymentGatewayEntityFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayEntityFactory__s_getInstance_0() int64 {
	PaymentGatewayEntityFactory__clinit()
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return PaymentGatewayEntity__new_0()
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_ENTITYFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_f248ced72de3, "PaymentGatewayEntityFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_f248ced72de3 int64 = 0

