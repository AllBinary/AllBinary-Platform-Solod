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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfoHttpStoreNoManipulation extends TransformInfoHttpStore
var TransformInfoHttpStoreNoManipulation__sinit int64 = 0
func TransformInfoHttpStoreNoManipulation__clinit() int64 {
	if (TransformInfoHttpStoreNoManipulation__sinit != 0) {
		return 0
	}
	TransformInfoHttpStoreNoManipulation__sinit = 1
	TransformInfoHttpStore__clinit()
	return 0
	return 0
}
func TransformInfoHttpStoreNoManipulation__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoHttpStoreNoManipulation__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TransformInfoHttpStore__init_2(this, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttpStoreNoManipulation__initFields(this)
	return 0
	return 0
}
func TransformInfoHttpStoreNoManipulation__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoHttpStoreNoManipulation__clinit()
	var this int64 = jnew(jcid_TransformInfoHttpStoreNoManipulation, jsize_TransformInfoHttpStoreNoManipulation)
	_ = this
	TransformInfoHttpStoreNoManipulation__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttpStoreNoManipulation__m_setObjectConfigFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	jm_setObjectConfigFileName_1__hS(this, l_value)
	if (jexc != 0) {
		return 0
	}
	jm_setObjectConfigInterface_1__hU(this, jm_getInstance_2__hOU(TransformInfoObjectConfigNoManipulationFactory__s_getInstance_0(), this, jm_getObjectConfigFilePath_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoHttpStoreNoManipulation__m_setObjectConfig_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	jthrow(Exception__new_1(jr_literal(&jls_6da7ecd6071e, "Should not set from config")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_6da7ecd6071e int64 = 0

