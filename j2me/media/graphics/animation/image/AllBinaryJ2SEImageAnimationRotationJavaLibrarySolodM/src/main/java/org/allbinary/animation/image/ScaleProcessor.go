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
// jclass ScaleProcessor extends ScaleBaseProcessor
// jfield ScaleProcessor logUtil commonStrings imageScaleUtil
var ScaleProcessor__sinit int64 = 0
var ScaleProcessor__sv_instanceC int64 = 0
func ScaleProcessor__sget_instanceC() int64 {
	ScaleProcessor__clinit()
	return ScaleProcessor__sv_instanceC
	return 0
}
func ScaleProcessor__sset_instanceC(v int64) int64 {
	ScaleProcessor__clinit()
	ScaleProcessor__sv_instanceC = v
	return v
	return 0
}
func ScaleProcessor__clinit() int64 {
	if (ScaleProcessor__sinit != 0) {
		return 0
	}
	ScaleProcessor__sinit = 1
	ScaleBaseProcessor__clinit()
	ScaleProcessor__sv_instanceC = ScaleProcessor__new_0()
	return 0
	return 0
}
func ScaleProcessor__initFields(this int64) int64 {
	ScaleProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ScaleProcessor__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ScaleProcessor__uset_imageScaleUtil(this, ImageScaleUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ScaleProcessor__init_0(this int64) int64 {
	ScaleBaseProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ScaleProcessor__initFields(this)
	return 0
}
func ScaleProcessor__new_0() int64 {
	ScaleProcessor__clinit()
	var this int64 = jnew(jcid_ScaleProcessor, jsize_ScaleProcessor)
	_ = this
	ScaleProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ScaleProcessor__s_getInstance_0() int64 {
	ScaleProcessor__clinit()
	return ScaleProcessor__sget_instanceC()
	return 0
	return 0
}
func ScaleProcessor__m_update_8__pOAAIDDDD(this int64, p_originalImage int64, p_originalImageArray int64, p_ximageToShowArray int64, p_unused int64, p_scaleX int64, p_scaleY int64, p_maxScaleX int64, p_maxScaleY int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_originalImageArray int64 = p_originalImageArray
	_ = l_originalImageArray
	var l_ximageToShowArray int64 = p_ximageToShowArray
	_ = l_ximageToShowArray
	var l_unused int64 = p_unused
	_ = l_unused
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	var l_maxScaleX int64 = p_maxScaleX
	_ = l_maxScaleX
	var l_maxScaleY int64 = p_maxScaleY
	_ = l_maxScaleY
	for {
		jm_scale2_8__hOAAIDDDD(ScaleProcessor__uget_imageScaleUtil(this), l_originalImage, l_originalImageArray, l_ximageToShowArray, l_unused, l_scaleX, l_scaleY, l_maxScaleX, l_maxScaleY)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(ScaleProcessor__uget_logUtil(this), jgetf_EXCEPTION(ScaleProcessor__uget_commonStrings(this)), this, jgetf_UPDATE(ScaleProcessor__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

