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
// jclass InitHelperFactory extends Object implements TagHelperFactoryInterface
var InitHelperFactory__sinit int64 = 0
var InitHelperFactory__sv_CLASSNAME int64 = 0
func InitHelperFactory__sget_CLASSNAME() int64 {
	InitHelperFactory__clinit()
	return InitHelperFactory__sv_CLASSNAME
	return 0
}
func InitHelperFactory__sset_CLASSNAME(v int64) int64 {
	InitHelperFactory__clinit()
	InitHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var InitHelperFactory__sv_FACTORYNAME int64 = 0
func InitHelperFactory__sget_FACTORYNAME() int64 {
	InitHelperFactory__clinit()
	return InitHelperFactory__sv_FACTORYNAME
	return 0
}
func InitHelperFactory__sset_FACTORYNAME(v int64) int64 {
	InitHelperFactory__clinit()
	InitHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func InitHelperFactory__clinit() int64 {
	if (InitHelperFactory__sinit != 0) {
		return 0
	}
	InitHelperFactory__sinit = 1
	Object__clinit()
	InitHelperFactory__sv_CLASSNAME = jr_literal(&jls_447e8c1ba94f, "admin.taghelpers.InitHelper")
	InitHelperFactory__sv_FACTORYNAME = jr_literal(&jls_d020e2c43431, "InitHelperFactory")
	return 0
	return 0
}
func InitHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InitHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitHelperFactory__initFields(this)
	return 0
	return 0
}
func InitHelperFactory__new_0() int64 {
	InitHelperFactory__clinit()
	var this int64 = jnew(jcid_InitHelperFactory, jsize_InitHelperFactory)
	_ = this
	InitHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(InitHelperFactory__uget_FACTORYNAME(this), InitHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_447e8c1ba94f int64 = 0
var jls_d020e2c43431 int64 = 0

