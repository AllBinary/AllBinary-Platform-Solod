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
// jpackage taghelpers
// jclass ValidatedViewHelperFactory extends Object implements TagHelperFactoryInterface
var ValidatedViewHelperFactory__sinit int64 = 0
var ValidatedViewHelperFactory__sv_CLASSNAME int64 = 0
func ValidatedViewHelperFactory__sget_CLASSNAME() int64 {
	ValidatedViewHelperFactory__clinit()
	return ValidatedViewHelperFactory__sv_CLASSNAME
	return 0
}
func ValidatedViewHelperFactory__sset_CLASSNAME(v int64) int64 {
	ValidatedViewHelperFactory__clinit()
	ValidatedViewHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var ValidatedViewHelperFactory__sv_FACTORYNAME int64 = 0
func ValidatedViewHelperFactory__sget_FACTORYNAME() int64 {
	ValidatedViewHelperFactory__clinit()
	return ValidatedViewHelperFactory__sv_FACTORYNAME
	return 0
}
func ValidatedViewHelperFactory__sset_FACTORYNAME(v int64) int64 {
	ValidatedViewHelperFactory__clinit()
	ValidatedViewHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func ValidatedViewHelperFactory__clinit() int64 {
	if (ValidatedViewHelperFactory__sinit != 0) {
		return 0
	}
	ValidatedViewHelperFactory__sinit = 1
	Object__clinit()
	ValidatedViewHelperFactory__sv_CLASSNAME = jr_literal(&jls_3da1e24e01d9, "taghelpers.ValidationViewHelper")
	ValidatedViewHelperFactory__sv_FACTORYNAME = jr_literal(&jls_dbc438ffbf06, "taghelpers.ValidationViewHelperFactory")
	return 0
	return 0
}
func ValidatedViewHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ValidatedViewHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ValidatedViewHelperFactory__initFields(this)
	return 0
	return 0
}
func ValidatedViewHelperFactory__new_0() int64 {
	ValidatedViewHelperFactory__clinit()
	var this int64 = jnew(jcid_ValidatedViewHelperFactory, jsize_ValidatedViewHelperFactory)
	_ = this
	ValidatedViewHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidatedViewHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(ValidatedViewHelperFactory__uget_FACTORYNAME(this), ValidatedViewHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_3da1e24e01d9 int64 = 0
var jls_dbc438ffbf06 int64 = 0

