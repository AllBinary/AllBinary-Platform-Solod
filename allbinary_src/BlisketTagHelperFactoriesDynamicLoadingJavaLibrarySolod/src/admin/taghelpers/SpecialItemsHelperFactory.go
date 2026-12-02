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
// jclass SpecialItemsHelperFactory extends Object implements TagHelperFactoryInterface
var SpecialItemsHelperFactory__sinit int64 = 0
var SpecialItemsHelperFactory__sv_CLASSNAME int64 = 0
func SpecialItemsHelperFactory__sget_CLASSNAME() int64 {
	SpecialItemsHelperFactory__clinit()
	return SpecialItemsHelperFactory__sv_CLASSNAME
	return 0
}
func SpecialItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	SpecialItemsHelperFactory__clinit()
	SpecialItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var SpecialItemsHelperFactory__sv_FACTORYNAME int64 = 0
func SpecialItemsHelperFactory__sget_FACTORYNAME() int64 {
	SpecialItemsHelperFactory__clinit()
	return SpecialItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func SpecialItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	SpecialItemsHelperFactory__clinit()
	SpecialItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func SpecialItemsHelperFactory__clinit() int64 {
	if (SpecialItemsHelperFactory__sinit != 0) {
		return 0
	}
	SpecialItemsHelperFactory__sinit = 1
	Object__clinit()
	SpecialItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_f925fce00ee0, "admin.taghelpers.SpecialItemsHelper")
	SpecialItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_70492e95fa92, "SpecialItemsHelperFactory")
	return 0
	return 0
}
func SpecialItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func SpecialItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SpecialItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func SpecialItemsHelperFactory__new_0() int64 {
	SpecialItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_SpecialItemsHelperFactory, jsize_SpecialItemsHelperFactory)
	_ = this
	SpecialItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SpecialItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(SpecialItemsHelperFactory__uget_FACTORYNAME(this), SpecialItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_f925fce00ee0 int64 = 0
var jls_70492e95fa92 int64 = 0

