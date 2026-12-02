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
// jpackage org.allbinary.media.image
// jclass CanvasExpandUtil extends Object
// jfield CanvasExpandUtil logUtil stringUtil
var CanvasExpandUtil__sinit int64 = 0
var CanvasExpandUtil__sv_instance int64 = 0
func CanvasExpandUtil__sget_instance() int64 {
	CanvasExpandUtil__clinit()
	return CanvasExpandUtil__sv_instance
	return 0
}
func CanvasExpandUtil__sset_instance(v int64) int64 {
	CanvasExpandUtil__clinit()
	CanvasExpandUtil__sv_instance = v
	return v
	return 0
}
func CanvasExpandUtil__clinit() int64 {
	if (CanvasExpandUtil__sinit != 0) {
		return 0
	}
	CanvasExpandUtil__sinit = 1
	Object__clinit()
	CanvasExpandUtil__sv_instance = CanvasExpandUtil__new_0()
	return 0
	return 0
}
func CanvasExpandUtil__initFields(this int64) int64 {
	CanvasExpandUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CanvasExpandUtil__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasExpandUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CanvasExpandUtil__initFields(this)
	return 0
}
func CanvasExpandUtil__new_0() int64 {
	CanvasExpandUtil__clinit()
	var this int64 = jnew(jcid_CanvasExpandUtil, jsize_CanvasExpandUtil)
	_ = this
	CanvasExpandUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CanvasExpandUtil__s_getInstance_0() int64 {
	CanvasExpandUtil__clinit()
	return CanvasExpandUtil__sget_instance()
	return 0
	return 0
}
func CanvasExpandUtil__m_process_4__pOIIO(this int64, p_imageProcessorInput int64, p_increaseX int64, p_increaseY int64, p_visitor int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	var l_increaseX int64 = p_increaseX
	_ = l_increaseX
	var l_increaseY int64 = p_increaseY
	_ = l_increaseY
	var l_visitor int64 = p_visitor
	_ = l_visitor
	var l_imageUtil int64 = ImageUtil__s_getInstance_0()
	_ = l_imageUtil
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageArray int64 = jm_getBufferedImageArray_0(l_imageProcessorInput)
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_subBufferedImageArray int64 = jr_newArray(jr_alen(l_bufferedImageArray))
	_ = l_subBufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_bufferedImageArray)
	_ = l_size
	var l_bufferedImage int64 = 0
	_ = l_bufferedImage
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69664 bool = true
		_ = jfirst_N69664
		for {
			if (!jfirst_N69664) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69664 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_bufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			jr_aset(l_subBufferedImageArray, l_index, jm_createBufferedImage_4__hOIIZ(l_imageUtil, l_bufferedImage, ji((jm_getWidth_0(l_bufferedImage) + l_increaseX)), ji((jm_getHeight_0(l_bufferedImage) + l_increaseY)), 0))
			if (jexc != 0) {
				break
			}
			jm_visit_3__hOSI(l_visitor, jr_aget(l_subBufferedImageArray, l_index), jgetf_EMPTY_STRING(CanvasExpandUtil__uget_stringUtil(this)), l_index)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

