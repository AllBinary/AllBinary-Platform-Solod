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
// jclass TransformInfoHttpStoreFactory extends Object implements TransformInfoFactoryInterface
var TransformInfoHttpStoreFactory__sinit int64 = 0
var TransformInfoHttpStoreFactory__sv_instance int64 = 0
func TransformInfoHttpStoreFactory__sget_instance() int64 {
	TransformInfoHttpStoreFactory__clinit()
	return TransformInfoHttpStoreFactory__sv_instance
	return 0
}
func TransformInfoHttpStoreFactory__sset_instance(v int64) int64 {
	TransformInfoHttpStoreFactory__clinit()
	TransformInfoHttpStoreFactory__sv_instance = v
	return v
	return 0
}
func TransformInfoHttpStoreFactory__clinit() int64 {
	if (TransformInfoHttpStoreFactory__sinit != 0) {
		return 0
	}
	TransformInfoHttpStoreFactory__sinit = 1
	Object__clinit()
	TransformInfoHttpStoreFactory__sv_instance = TransformInfoHttpStoreFactory__new_0()
	return 0
	return 0
}
func TransformInfoHttpStoreFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TransformInfoHttpStoreFactory__s_getInstance_0() int64 {
	TransformInfoHttpStoreFactory__clinit()
	return TransformInfoHttpStoreFactory__sget_instance()
	return 0
	return 0
}
func TransformInfoHttpStoreFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoHttpStoreFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoHttpStoreFactory__new_0() int64 {
	TransformInfoHttpStoreFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoHttpStoreFactory, jsize_TransformInfoHttpStoreFactory)
	_ = this
	TransformInfoHttpStoreFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoHttpStoreFactory__m_getInstance_3__pOOO(this int64, p_databaseHashMap int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_databaseHashMap int64 = p_databaseHashMap
	_ = l_databaseHashMap
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return TransformInfoHttpStore__new_3(l_databaseHashMap, l_propertiesHashMap, l_pageContext)
	return 0
	return 0
}

