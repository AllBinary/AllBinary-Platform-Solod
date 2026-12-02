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
// jclass AdminConfigurationRequestHelperFactory extends Object implements TagHelperFactoryInterface
var AdminConfigurationRequestHelperFactory__sinit int64 = 0
var AdminConfigurationRequestHelperFactory__sv_CLASSNAME int64 = 0
func AdminConfigurationRequestHelperFactory__sget_CLASSNAME() int64 {
	AdminConfigurationRequestHelperFactory__clinit()
	return AdminConfigurationRequestHelperFactory__sv_CLASSNAME
	return 0
}
func AdminConfigurationRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	AdminConfigurationRequestHelperFactory__clinit()
	AdminConfigurationRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var AdminConfigurationRequestHelperFactory__sv_FACTORYNAME int64 = 0
func AdminConfigurationRequestHelperFactory__sget_FACTORYNAME() int64 {
	AdminConfigurationRequestHelperFactory__clinit()
	return AdminConfigurationRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func AdminConfigurationRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	AdminConfigurationRequestHelperFactory__clinit()
	AdminConfigurationRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func AdminConfigurationRequestHelperFactory__clinit() int64 {
	if (AdminConfigurationRequestHelperFactory__sinit != 0) {
		return 0
	}
	AdminConfigurationRequestHelperFactory__sinit = 1
	Object__clinit()
	AdminConfigurationRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_8e8a3b17e20b, "admin.taghelpers.AdminConfigurationRequestHelper")
	AdminConfigurationRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_6e8aee02efd6, "AdminConfigurationRequestHelperFactory")
	return 0
	return 0
}
func AdminConfigurationRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AdminConfigurationRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdminConfigurationRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func AdminConfigurationRequestHelperFactory__new_0() int64 {
	AdminConfigurationRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_AdminConfigurationRequestHelperFactory, jsize_AdminConfigurationRequestHelperFactory)
	_ = this
	AdminConfigurationRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdminConfigurationRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(AdminConfigurationRequestHelperFactory__uget_FACTORYNAME(this), AdminConfigurationRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_8e8a3b17e20b int64 = 0
var jls_6e8aee02efd6 int64 = 0

