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
// jclass CustomLoaderHelperFactory extends Object implements TagHelperFactoryInterface
var CustomLoaderHelperFactory__sinit int64 = 0
var CustomLoaderHelperFactory__sv_CLASSNAME int64 = 0
func CustomLoaderHelperFactory__sget_CLASSNAME() int64 {
	CustomLoaderHelperFactory__clinit()
	return CustomLoaderHelperFactory__sv_CLASSNAME
	return 0
}
func CustomLoaderHelperFactory__sset_CLASSNAME(v int64) int64 {
	CustomLoaderHelperFactory__clinit()
	CustomLoaderHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var CustomLoaderHelperFactory__sv_FACTORYNAME int64 = 0
func CustomLoaderHelperFactory__sget_FACTORYNAME() int64 {
	CustomLoaderHelperFactory__clinit()
	return CustomLoaderHelperFactory__sv_FACTORYNAME
	return 0
}
func CustomLoaderHelperFactory__sset_FACTORYNAME(v int64) int64 {
	CustomLoaderHelperFactory__clinit()
	CustomLoaderHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func CustomLoaderHelperFactory__clinit() int64 {
	if (CustomLoaderHelperFactory__sinit != 0) {
		return 0
	}
	CustomLoaderHelperFactory__sinit = 1
	Object__clinit()
	CustomLoaderHelperFactory__sv_CLASSNAME = jr_literal(&jls_eaf1081e06d6, "admin.taghelpers.CustomLoaderHelper")
	CustomLoaderHelperFactory__sv_FACTORYNAME = jr_literal(&jls_815d2fa7009d, "CustomLoaderHelperFactory")
	return 0
	return 0
}
func CustomLoaderHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CustomLoaderHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomLoaderHelperFactory__initFields(this)
	return 0
	return 0
}
func CustomLoaderHelperFactory__new_0() int64 {
	CustomLoaderHelperFactory__clinit()
	var this int64 = jnew(jcid_CustomLoaderHelperFactory, jsize_CustomLoaderHelperFactory)
	_ = this
	CustomLoaderHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomLoaderHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_abeClientInformation int64 = ServiceClientInformationInterfaceFactory__s_getInstance_0()
	_ = l_abeClientInformation
	if (jexc != 0) {
		return 0
	}
	return HelperFactory__s_getInstance_5__hOSSOO(l_abeClientInformation, CustomLoaderHelperFactory__uget_FACTORYNAME(this), CustomLoaderHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
func CustomLoaderHelperFactory__m_getInstance_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	return HelperFactory__s_getInstance_3__hOSS(l_abeClientInformation, CustomLoaderHelperFactory__uget_FACTORYNAME(this), CustomLoaderHelperFactory__sget_CLASSNAME())
	return 0
	return 0
}
var jls_eaf1081e06d6 int64 = 0
var jls_815d2fa7009d int64 = 0

