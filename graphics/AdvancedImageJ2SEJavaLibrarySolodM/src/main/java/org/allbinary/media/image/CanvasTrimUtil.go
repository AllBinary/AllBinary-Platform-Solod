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
// jclass CanvasTrimUtil extends Object
// jfield CanvasTrimUtil logUtil stringUtil
var CanvasTrimUtil__sinit int64 = 0
var CanvasTrimUtil__sv_instance int64 = 0
func CanvasTrimUtil__sget_instance() int64 {
	CanvasTrimUtil__clinit()
	return CanvasTrimUtil__sv_instance
	return 0
}
func CanvasTrimUtil__sset_instance(v int64) int64 {
	CanvasTrimUtil__clinit()
	CanvasTrimUtil__sv_instance = v
	return v
	return 0
}
func CanvasTrimUtil__clinit() int64 {
	if (CanvasTrimUtil__sinit != 0) {
		return 0
	}
	CanvasTrimUtil__sinit = 1
	Object__clinit()
	CanvasTrimUtil__sv_instance = CanvasTrimUtil__new_0()
	return 0
	return 0
}
func CanvasTrimUtil__initFields(this int64) int64 {
	CanvasTrimUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CanvasTrimUtil__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CanvasTrimUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CanvasTrimUtil__initFields(this)
	return 0
}
func CanvasTrimUtil__new_0() int64 {
	CanvasTrimUtil__clinit()
	var this int64 = jnew(jcid_CanvasTrimUtil, jsize_CanvasTrimUtil)
	_ = this
	CanvasTrimUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CanvasTrimUtil__s_getInstance_0() int64 {
	CanvasTrimUtil__clinit()
	return CanvasTrimUtil__sget_instance()
	return 0
	return 0
}
func CanvasTrimUtil__m_process_6__pOIIIIO(this int64, p_imageProcessorInput int64, p_cutCanvasFromLeftReduction int64, p_cutCanvasFromTopReduction int64, p_cutCanvasFromRightReduction int64, p_cutCanvasFromBottomReduction int64, p_visitor int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	var l_cutCanvasFromLeftReduction int64 = p_cutCanvasFromLeftReduction
	_ = l_cutCanvasFromLeftReduction
	var l_cutCanvasFromTopReduction int64 = p_cutCanvasFromTopReduction
	_ = l_cutCanvasFromTopReduction
	var l_cutCanvasFromRightReduction int64 = p_cutCanvasFromRightReduction
	_ = l_cutCanvasFromRightReduction
	var l_cutCanvasFromBottomReduction int64 = p_cutCanvasFromBottomReduction
	_ = l_cutCanvasFromBottomReduction
	var l_visitor int64 = p_visitor
	_ = l_visitor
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
		var jfirst_N67711 bool = true
		_ = jfirst_N67711
		for {
			if (!jfirst_N67711) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67711 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_bufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			jr_aset(l_subBufferedImageArray, l_index, jm_getSubimage_4__hIIUU(l_bufferedImage, l_cutCanvasFromLeftReduction, l_cutCanvasFromTopReduction, ji((ji((jm_getWidth_0(l_bufferedImage) - l_cutCanvasFromLeftReduction)) - l_cutCanvasFromRightReduction)), ji((ji((jm_getHeight_0(l_bufferedImage) - l_cutCanvasFromTopReduction)) - l_cutCanvasFromBottomReduction))))
			if (jexc != 0) {
				break
			}
			jm_visit_3__hOSI(l_visitor, jr_aget(l_subBufferedImageArray, l_index), jgetf_EMPTY_STRING(CanvasTrimUtil__uget_stringUtil(this)), l_index)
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

