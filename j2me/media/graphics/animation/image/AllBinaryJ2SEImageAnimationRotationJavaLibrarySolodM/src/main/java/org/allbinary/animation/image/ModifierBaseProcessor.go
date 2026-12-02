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
// jclass ModifierBaseProcessor extends Object
var ModifierBaseProcessor__sinit int64 = 0
var ModifierBaseProcessor__sv_instance int64 = 0
func ModifierBaseProcessor__sget_instance() int64 {
	ModifierBaseProcessor__clinit()
	return ModifierBaseProcessor__sv_instance
	return 0
}
func ModifierBaseProcessor__sset_instance(v int64) int64 {
	ModifierBaseProcessor__clinit()
	ModifierBaseProcessor__sv_instance = v
	return v
	return 0
}
func ModifierBaseProcessor__clinit() int64 {
	if (ModifierBaseProcessor__sinit != 0) {
		return 0
	}
	ModifierBaseProcessor__sinit = 1
	Object__clinit()
	ModifierBaseProcessor__sv_instance = ModifierBaseProcessor__new_0()
	return 0
	return 0
}
func ModifierBaseProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func ModifierBaseProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ModifierBaseProcessor__initFields(this)
	return 0
}
func ModifierBaseProcessor__new_0() int64 {
	ModifierBaseProcessor__clinit()
	var this int64 = jnew(jcid_ModifierBaseProcessor, jsize_ModifierBaseProcessor)
	_ = this
	ModifierBaseProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ModifierBaseProcessor__s_getInstance_0() int64 {
	ModifierBaseProcessor__clinit()
	return ModifierBaseProcessor__sget_instance()
	return 0
	return 0
}
func ModifierBaseProcessor__m_updateColor_5__pOOOIO(this int64, p_imageModifierUtil int64, p_originalImage int64, p_imageToShow int64, p_index int64, p_basicColor int64) int64 {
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
	return 0
	return 0
}
func ModifierBaseProcessor__m_updateAlpha_5__pOOOII(this int64, p_imageModifierUtil int64, p_originalImage int64, p_imageToShow int64, p_index int64, p_alpha int64) int64 {
	var l_imageModifierUtil int64 = p_imageModifierUtil
	_ = l_imageModifierUtil
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_imageToShow int64 = p_imageToShow
	_ = l_imageToShow
	var l_index int64 = p_index
	_ = l_index
	var l_alpha int64 = p_alpha
	_ = l_alpha
	return 0
	return 0
}

