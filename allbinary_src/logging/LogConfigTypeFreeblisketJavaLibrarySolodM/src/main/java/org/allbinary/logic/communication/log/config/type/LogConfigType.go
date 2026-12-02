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
// jpackage org.allbinary.logic.communication.log.config.type
// jclass LogConfigType extends Object
// jfield LogConfigType logUtil name description
var LogConfigType__sinit int64 = 0
var LogConfigType__sv_availableLogConfigTypes int64 = 0
func LogConfigType__sget_availableLogConfigTypes() int64 {
	LogConfigType__clinit()
	return LogConfigType__sv_availableLogConfigTypes
	return 0
}
func LogConfigType__sset_availableLogConfigTypes(v int64) int64 {
	LogConfigType__clinit()
	LogConfigType__sv_availableLogConfigTypes = v
	return v
	return 0
}
func LogConfigType__clinit() int64 {
	if (LogConfigType__sinit != 0) {
		return 0
	}
	LogConfigType__sinit = 1
	Object__clinit()
	LogConfigType__sv_availableLogConfigTypes = BasicArrayListD__new_0()
	return 0
	return 0
}
func LogConfigType__initFields(this int64) int64 {
	LogConfigType__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigType__init_2(this int64, p_name int64, p_description int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_description int64 = p_description
	_ = l_description
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogConfigType__initFields(this)
	LogConfigType__uset_name(this, l_name)
	LogConfigType__uset_description(this, l_description)
	jm_add_1__hO(LogConfigType__sget_availableLogConfigTypes(), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigType__new_2(p_name int64, p_description int64) int64 {
	LogConfigType__clinit()
	var this int64 = jnew(jcid_LogConfigType, jsize_LogConfigType)
	_ = this
	LogConfigType__init_2(this, p_name, p_description)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogConfigType__m_getName_0(this int64) int64 {
	return LogConfigType__uget_name(this)
	return 0
	return 0
}
func LogConfigType__m_getDescription_0(this int64) int64 {
	return LogConfigType__uget_description(this)
	return 0
	return 0
}
func LogConfigType__m_setName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	LogConfigType__uset_name(this, l_value)
	return 0
	return 0
}
func LogConfigType__m_setDescription_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	LogConfigType__uset_description(this, l_value)
	return 0
	return 0
}

