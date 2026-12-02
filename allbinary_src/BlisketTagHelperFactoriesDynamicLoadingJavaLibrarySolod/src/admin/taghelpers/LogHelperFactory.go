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
// jclass LogHelperFactory extends Object implements TagHelperFactoryInterface
var LogHelperFactory__sinit int64 = 0
var LogHelperFactory__sv_CLASSNAME int64 = 0
func LogHelperFactory__sget_CLASSNAME() int64 {
	LogHelperFactory__clinit()
	return LogHelperFactory__sv_CLASSNAME
	return 0
}
func LogHelperFactory__sset_CLASSNAME(v int64) int64 {
	LogHelperFactory__clinit()
	LogHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var LogHelperFactory__sv_FACTORYNAME int64 = 0
func LogHelperFactory__sget_FACTORYNAME() int64 {
	LogHelperFactory__clinit()
	return LogHelperFactory__sv_FACTORYNAME
	return 0
}
func LogHelperFactory__sset_FACTORYNAME(v int64) int64 {
	LogHelperFactory__clinit()
	LogHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func LogHelperFactory__clinit() int64 {
	if (LogHelperFactory__sinit != 0) {
		return 0
	}
	LogHelperFactory__sinit = 1
	Object__clinit()
	LogHelperFactory__sv_CLASSNAME = jr_literal(&jls_f3999b101d39, "admin.taghelpers.LogHelper")
	LogHelperFactory__sv_FACTORYNAME = jr_literal(&jls_56648d7ccb9c, "LogelperFactory")
	return 0
	return 0
}
func LogHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func LogHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogHelperFactory__initFields(this)
	return 0
	return 0
}
func LogHelperFactory__new_0() int64 {
	LogHelperFactory__clinit()
	var this int64 = jnew(jcid_LogHelperFactory, jsize_LogHelperFactory)
	_ = this
	LogHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(LogHelperFactory__uget_FACTORYNAME(this), LogHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_f3999b101d39 int64 = 0
var jls_56648d7ccb9c int64 = 0

