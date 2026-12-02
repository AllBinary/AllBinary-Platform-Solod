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
// jpackage org.allbinary.media.image
// jclass ImageProcessorInput extends Object
// jfield ImageProcessorInput bufferedImageArray files
var ImageProcessorInput__sinit int64 = 0
func ImageProcessorInput__clinit() int64 {
	if (ImageProcessorInput__sinit != 0) {
		return 0
	}
	ImageProcessorInput__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageProcessorInput__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageProcessorInput__init_2(this int64, p_files int64, p_bufferedImageArray int64) int64 {
	var l_files int64 = p_files
	_ = l_files
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageProcessorInput__initFields(this)
	ImageProcessorInput__uset_bufferedImageArray(this, l_bufferedImageArray)
	ImageProcessorInput__uset_files(this, l_files)
	return 0
	return 0
}
func ImageProcessorInput__new_2(p_files int64, p_bufferedImageArray int64) int64 {
	ImageProcessorInput__clinit()
	var this int64 = jnew(jcid_ImageProcessorInput, jsize_ImageProcessorInput)
	_ = this
	ImageProcessorInput__init_2(this, p_files, p_bufferedImageArray)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageProcessorInput__m_getBufferedImageArray_0(this int64) int64 {
	return ImageProcessorInput__uget_bufferedImageArray(this)
	return 0
	return 0
}
func ImageProcessorInput__m_getFiles_0(this int64) int64 {
	return ImageProcessorInput__uget_files(this)
	return 0
	return 0
}

