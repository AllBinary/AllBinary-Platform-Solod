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
// jclass SetColorProcessor extends ModifierBaseProcessor
var SetColorProcessor__sinit int64 = 0
var SetColorProcessor__sv_instanceC int64 = 0
func SetColorProcessor__sget_instanceC() int64 {
	SetColorProcessor__clinit()
	return SetColorProcessor__sv_instanceC
	return 0
}
func SetColorProcessor__sset_instanceC(v int64) int64 {
	SetColorProcessor__clinit()
	SetColorProcessor__sv_instanceC = v
	return v
	return 0
}
func SetColorProcessor__clinit() int64 {
	if (SetColorProcessor__sinit != 0) {
		return 0
	}
	SetColorProcessor__sinit = 1
	ModifierBaseProcessor__clinit()
	SetColorProcessor__sv_instanceC = SetColorProcessor__new_0()
	return 0
	return 0
}
func SetColorProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func SetColorProcessor__init_0(this int64) int64 {
	ModifierBaseProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SetColorProcessor__initFields(this)
	return 0
}
func SetColorProcessor__new_0() int64 {
	SetColorProcessor__clinit()
	var this int64 = jnew(jcid_SetColorProcessor, jsize_SetColorProcessor)
	_ = this
	SetColorProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SetColorProcessor__s_getInstance_0() int64 {
	SetColorProcessor__clinit()
	return SetColorProcessor__sget_instanceC()
	return 0
	return 0
}
func SetColorProcessor__m_updateColor_5__pOOOIO(this int64, p_imageModifierUtil int64, p_originalImage int64, p_imageToShow int64, p_index int64, p_basicColor int64) int64 {
	var l_imageModifierUtil int64 = p_imageModifierUtil
	_ = l_imageModifierUtil
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_imageToShow int64 = p_imageToShow
	_ = l_imageToShow
	var l_index int64 = p_index
	_ = l_index
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	jm_setColor_4__hOOIO(l_imageModifierUtil, l_originalImage, l_imageToShow, l_index, l_basicColor)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

