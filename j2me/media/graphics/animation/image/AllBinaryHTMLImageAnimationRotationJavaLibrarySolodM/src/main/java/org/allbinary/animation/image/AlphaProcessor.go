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
// jpackage org.allbinary.animation.image
// jclass AlphaProcessor extends AlphaBaseProcessor
var AlphaProcessor__sinit int64 = 0
var AlphaProcessor__sv_instanceC int64 = 0
func AlphaProcessor__sget_instanceC() int64 {
	AlphaProcessor__clinit()
	return AlphaProcessor__sv_instanceC
	return 0
}
func AlphaProcessor__sset_instanceC(v int64) int64 {
	AlphaProcessor__clinit()
	AlphaProcessor__sv_instanceC = v
	return v
	return 0
}
func AlphaProcessor__clinit() int64 {
	if (AlphaProcessor__sinit != 0) {
		return 0
	}
	AlphaProcessor__sinit = 1
	AlphaBaseProcessor__clinit()
	AlphaProcessor__sv_instanceC = AlphaProcessor__new_0()
	return 0
	return 0
}
func AlphaProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func AlphaProcessor__init_0(this int64) int64 {
	AlphaBaseProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AlphaProcessor__initFields(this)
	return 0
}
func AlphaProcessor__new_0() int64 {
	AlphaProcessor__clinit()
	var this int64 = jnew(jcid_AlphaProcessor, jsize_AlphaProcessor)
	_ = this
	AlphaProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AlphaProcessor__s_getInstance_0() int64 {
	AlphaProcessor__clinit()
	return AlphaProcessor__sget_instanceC()
	return 0
	return 0
}
func AlphaProcessor__m_setAlpha_4__pOOOI(this int64, p_imageModifierUtil int64, p_originalImage int64, p_imageToShow int64, p_alpha int64) int64 {
	var l_imageModifierUtil int64 = p_imageModifierUtil
	_ = l_imageModifierUtil
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_imageToShow int64 = p_imageToShow
	_ = l_imageToShow
	var l_alpha int64 = p_alpha
	_ = l_alpha
	jm_setAlpha3_2__hOI(l_imageModifierUtil, l_imageToShow, l_alpha)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

