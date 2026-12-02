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
// jclass AdminConfigurationHelperFactory extends Object implements TagHelperFactoryInterface
var AdminConfigurationHelperFactory__sinit int64 = 0
var AdminConfigurationHelperFactory__sv_CLASSNAME int64 = 0
func AdminConfigurationHelperFactory__sget_CLASSNAME() int64 {
	AdminConfigurationHelperFactory__clinit()
	return AdminConfigurationHelperFactory__sv_CLASSNAME
	return 0
}
func AdminConfigurationHelperFactory__sset_CLASSNAME(v int64) int64 {
	AdminConfigurationHelperFactory__clinit()
	AdminConfigurationHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var AdminConfigurationHelperFactory__sv_FACTORYNAME int64 = 0
func AdminConfigurationHelperFactory__sget_FACTORYNAME() int64 {
	AdminConfigurationHelperFactory__clinit()
	return AdminConfigurationHelperFactory__sv_FACTORYNAME
	return 0
}
func AdminConfigurationHelperFactory__sset_FACTORYNAME(v int64) int64 {
	AdminConfigurationHelperFactory__clinit()
	AdminConfigurationHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func AdminConfigurationHelperFactory__clinit() int64 {
	if (AdminConfigurationHelperFactory__sinit != 0) {
		return 0
	}
	AdminConfigurationHelperFactory__sinit = 1
	Object__clinit()
	AdminConfigurationHelperFactory__sv_CLASSNAME = jr_literal(&jls_c873aec20dcf, "admin.taghelpers.AdminConfigurationHelper")
	AdminConfigurationHelperFactory__sv_FACTORYNAME = jr_literal(&jls_3ea384520a12, "AdminConfigurationHelperFactory")
	return 0
	return 0
}
func AdminConfigurationHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AdminConfigurationHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdminConfigurationHelperFactory__initFields(this)
	return 0
	return 0
}
func AdminConfigurationHelperFactory__new_0() int64 {
	AdminConfigurationHelperFactory__clinit()
	var this int64 = jnew(jcid_AdminConfigurationHelperFactory, jsize_AdminConfigurationHelperFactory)
	_ = this
	AdminConfigurationHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdminConfigurationHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(AdminConfigurationHelperFactory__uget_FACTORYNAME(this), AdminConfigurationHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_c873aec20dcf int64 = 0
var jls_3ea384520a12 int64 = 0

