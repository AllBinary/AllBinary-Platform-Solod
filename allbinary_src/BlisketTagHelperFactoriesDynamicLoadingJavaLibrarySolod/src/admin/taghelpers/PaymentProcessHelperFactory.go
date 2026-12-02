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
// jclass PaymentProcessHelperFactory extends Object implements TagHelperFactoryInterface
var PaymentProcessHelperFactory__sinit int64 = 0
var PaymentProcessHelperFactory__sv_CLASSNAME int64 = 0
func PaymentProcessHelperFactory__sget_CLASSNAME() int64 {
	PaymentProcessHelperFactory__clinit()
	return PaymentProcessHelperFactory__sv_CLASSNAME
	return 0
}
func PaymentProcessHelperFactory__sset_CLASSNAME(v int64) int64 {
	PaymentProcessHelperFactory__clinit()
	PaymentProcessHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PaymentProcessHelperFactory__sv_FACTORYNAME int64 = 0
func PaymentProcessHelperFactory__sget_FACTORYNAME() int64 {
	PaymentProcessHelperFactory__clinit()
	return PaymentProcessHelperFactory__sv_FACTORYNAME
	return 0
}
func PaymentProcessHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PaymentProcessHelperFactory__clinit()
	PaymentProcessHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PaymentProcessHelperFactory__clinit() int64 {
	if (PaymentProcessHelperFactory__sinit != 0) {
		return 0
	}
	PaymentProcessHelperFactory__sinit = 1
	Object__clinit()
	PaymentProcessHelperFactory__sv_CLASSNAME = jr_literal(&jls_3a0d728ad79b, "admin.taghelpers.PaymentProcessHelper")
	PaymentProcessHelperFactory__sv_FACTORYNAME = jr_literal(&jls_67ca01f1ec92, "PaymentProcessFactory")
	return 0
	return 0
}
func PaymentProcessHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentProcessHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentProcessHelperFactory__initFields(this)
	return 0
	return 0
}
func PaymentProcessHelperFactory__new_0() int64 {
	PaymentProcessHelperFactory__clinit()
	var this int64 = jnew(jcid_PaymentProcessHelperFactory, jsize_PaymentProcessHelperFactory)
	_ = this
	PaymentProcessHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentProcessHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PaymentProcessHelperFactory__uget_FACTORYNAME(this), PaymentProcessHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_3a0d728ad79b int64 = 0
var jls_67ca01f1ec92 int64 = 0

