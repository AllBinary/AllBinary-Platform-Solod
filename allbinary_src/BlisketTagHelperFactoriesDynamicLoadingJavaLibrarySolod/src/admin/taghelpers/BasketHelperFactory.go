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
// jclass BasketHelperFactory extends Object implements TagHelperFactoryInterface
var BasketHelperFactory__sinit int64 = 0
var BasketHelperFactory__sv_CLASSNAME int64 = 0
func BasketHelperFactory__sget_CLASSNAME() int64 {
	BasketHelperFactory__clinit()
	return BasketHelperFactory__sv_CLASSNAME
	return 0
}
func BasketHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasketHelperFactory__clinit()
	BasketHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasketHelperFactory__sv_FACTORYNAME int64 = 0
func BasketHelperFactory__sget_FACTORYNAME() int64 {
	BasketHelperFactory__clinit()
	return BasketHelperFactory__sv_FACTORYNAME
	return 0
}
func BasketHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasketHelperFactory__clinit()
	BasketHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasketHelperFactory__clinit() int64 {
	if (BasketHelperFactory__sinit != 0) {
		return 0
	}
	BasketHelperFactory__sinit = 1
	Object__clinit()
	BasketHelperFactory__sv_CLASSNAME = jr_literal(&jls_0b36bfbc292c, "admin.taghelpers.BasketHelper")
	BasketHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1c918109e26e, "BasketHelperFactory")
	return 0
	return 0
}
func BasketHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasketHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasketHelperFactory__initFields(this)
	return 0
	return 0
}
func BasketHelperFactory__new_0() int64 {
	BasketHelperFactory__clinit()
	var this int64 = jnew(jcid_BasketHelperFactory, jsize_BasketHelperFactory)
	_ = this
	BasketHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasketHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasketHelperFactory__uget_FACTORYNAME(this), BasketHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_0b36bfbc292c int64 = 0
var jls_1c918109e26e int64 = 0

