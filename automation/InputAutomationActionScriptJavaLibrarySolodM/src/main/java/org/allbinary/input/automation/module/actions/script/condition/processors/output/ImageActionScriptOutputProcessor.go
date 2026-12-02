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
// jpackage org.allbinary.input.automation.module.actions.script.condition.processors.output
// jclass ImageActionScriptOutputProcessor extends Object
// jfield ImageActionScriptOutputProcessor logUtil
var ImageActionScriptOutputProcessor__sinit int64 = 0
func ImageActionScriptOutputProcessor__clinit() int64 {
	if (ImageActionScriptOutputProcessor__sinit != 0) {
		return 0
	}
	ImageActionScriptOutputProcessor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageActionScriptOutputProcessor__initFields(this int64) int64 {
	ImageActionScriptOutputProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageActionScriptOutputProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageActionScriptOutputProcessor__initFields(this)
	return 0
	return 0
}
func ImageActionScriptOutputProcessor__new_0() int64 {
	ImageActionScriptOutputProcessor__clinit()
	var this int64 = jnew(jcid_ImageActionScriptOutputProcessor, jsize_ImageActionScriptOutputProcessor)
	_ = this
	ImageActionScriptOutputProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageActionScriptOutputProcessor__s_process_2__pOO(p_imageActionScriptOutputInterface int64, p_frame int64) int64 {
	ImageActionScriptOutputProcessor__clinit()
	var l_imageActionScriptOutputInterface int64 = p_imageActionScriptOutputInterface
	_ = l_imageActionScriptOutputInterface
	var l_frame int64 = p_frame
	_ = l_frame
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jr_concat(jr_literal(&jls_d23102af3128, "Start - Processing at: "), jm_toString_0(l_imageActionScriptOutputInterface)), jr_literal(&jls_c8d039882287, "ImageActionScriptOutputProcessor"), jgetf_PROCESS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_imageTypes int64 = jm_getImageTypes_0(l_imageActionScriptOutputInterface)
	_ = l_imageTypes
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getVector_0(l_imageTypes)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68658 bool = true
		_ = jfirst_N68658
		for {
			if (!jfirst_N68658) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68658 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_imageType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_imageType
			if (jexc != 0) {
				break
			}
			var l_imageIOInterface int64 = InputImageIOInterfaceFactory__s_getInstance_1__hO(l_imageType)
			_ = l_imageIOInterface
			if (jexc != 0) {
				break
			}
			jm_save_1__hO(l_imageIOInterface, l_frame)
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
var jls_d23102af3128 int64 = 0
var jls_c8d039882287 int64 = 0

