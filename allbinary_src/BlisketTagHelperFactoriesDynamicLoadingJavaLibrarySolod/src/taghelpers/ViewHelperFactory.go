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
// jclass ViewHelperFactory extends Object implements TagHelperFactoryInterface
var ViewHelperFactory__sinit int64 = 0
var ViewHelperFactory__sv_CLASSNAME int64 = 0
func ViewHelperFactory__sget_CLASSNAME() int64 {
	ViewHelperFactory__clinit()
	return ViewHelperFactory__sv_CLASSNAME
	return 0
}
func ViewHelperFactory__sset_CLASSNAME(v int64) int64 {
	ViewHelperFactory__clinit()
	ViewHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var ViewHelperFactory__sv_FACTORYNAME int64 = 0
func ViewHelperFactory__sget_FACTORYNAME() int64 {
	ViewHelperFactory__clinit()
	return ViewHelperFactory__sv_FACTORYNAME
	return 0
}
func ViewHelperFactory__sset_FACTORYNAME(v int64) int64 {
	ViewHelperFactory__clinit()
	ViewHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func ViewHelperFactory__clinit() int64 {
	if (ViewHelperFactory__sinit != 0) {
		return 0
	}
	ViewHelperFactory__sinit = 1
	Object__clinit()
	ViewHelperFactory__sv_CLASSNAME = jr_literal(&jls_42e87acb0660, "taghelpers.ViewHelper")
	ViewHelperFactory__sv_FACTORYNAME = jr_literal(&jls_6594e6187eb6, "taghelpers.ViewHelperFactory")
	return 0
	return 0
}
func ViewHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ViewHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ViewHelperFactory__initFields(this)
	return 0
	return 0
}
func ViewHelperFactory__new_0() int64 {
	ViewHelperFactory__clinit()
	var this int64 = jnew(jcid_ViewHelperFactory, jsize_ViewHelperFactory)
	_ = this
	ViewHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ViewHelperFactory__m_getInstance_2__pOO(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(ViewHelperFactory__uget_FACTORYNAME(this), ViewHelperFactory__uget_CLASSNAME(this), l_propertiesHashMap, l_pageContext)
	return 0
	return 0
}
var jls_42e87acb0660 int64 = 0
var jls_6594e6187eb6 int64 = 0

