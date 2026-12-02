//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.thread
// jclass BaseImageLoadingProcessor extends Object
var BaseImageLoadingProcessor__sinit int64 = 0
var BaseImageLoadingProcessor__sv_instance int64 = 0
func BaseImageLoadingProcessor__sget_instance() int64 {
	BaseImageLoadingProcessor__clinit()
	return BaseImageLoadingProcessor__sv_instance
	return 0
}
func BaseImageLoadingProcessor__sset_instance(v int64) int64 {
	BaseImageLoadingProcessor__clinit()
	BaseImageLoadingProcessor__sv_instance = v
	return v
	return 0
}
func BaseImageLoadingProcessor__clinit() int64 {
	if (BaseImageLoadingProcessor__sinit != 0) {
		return 0
	}
	BaseImageLoadingProcessor__sinit = 1
	Object__clinit()
	BaseImageLoadingProcessor__sv_instance = BaseImageLoadingProcessor__new_0()
	return 0
	return 0
}
func BaseImageLoadingProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func BaseImageLoadingProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return BaseImageLoadingProcessor__initFields(this)
	return 0
}
func BaseImageLoadingProcessor__new_0() int64 {
	BaseImageLoadingProcessor__clinit()
	var this int64 = jnew(jcid_BaseImageLoadingProcessor, jsize_BaseImageLoadingProcessor)
	_ = this
	BaseImageLoadingProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BaseImageLoadingProcessor__s_getInstance_0() int64 {
	BaseImageLoadingProcessor__clinit()
	return BaseImageLoadingProcessor__sget_instance()
	return 0
	return 0
}
func BaseImageLoadingProcessor__m_runTask_0(this int64) int64 {
	return 0
	return 0
}

