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
// jpackage org.allbinary.business.context.configuration
// jclass ContextConfigurationTableMapping extends Object implements TableMappingInterface
// jfield ContextConfigurationTableMapping contextConfigurationInterface
var ContextConfigurationTableMapping__sinit int64 = 0
func ContextConfigurationTableMapping__clinit() int64 {
	if (ContextConfigurationTableMapping__sinit != 0) {
		return 0
	}
	ContextConfigurationTableMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ContextConfigurationTableMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func ContextConfigurationTableMapping__init_1(this int64, p_contextConfigurationInterface int64) int64 {
	var l_contextConfigurationInterface int64 = p_contextConfigurationInterface
	_ = l_contextConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ContextConfigurationTableMapping__initFields(this)
	ContextConfigurationTableMapping__uset_contextConfigurationInterface(this, l_contextConfigurationInterface)
	return 0
	return 0
}
func ContextConfigurationTableMapping__new_1(p_contextConfigurationInterface int64) int64 {
	ContextConfigurationTableMapping__clinit()
	var this int64 = jnew(jcid_ContextConfigurationTableMapping, jsize_ContextConfigurationTableMapping)
	_ = this
	ContextConfigurationTableMapping__init_1(this, p_contextConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ContextConfigurationTableMapping__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func ContextConfigurationTableMapping__m_getKey_0(this int64) int64 {
	return jgetf_NAME(ContextConfigurationData__s_getInstance_0())
	return 0
	return 0
}
func ContextConfigurationTableMapping__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}

