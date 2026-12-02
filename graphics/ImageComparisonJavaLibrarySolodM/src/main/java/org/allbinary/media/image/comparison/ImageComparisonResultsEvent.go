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
// jpackage org.allbinary.media.image.comparison
// jclass ImageComparisonResultsEvent extends AllBinaryEventObject
// jfield ImageComparisonResultsEvent imageComparisonResult
var ImageComparisonResultsEvent__sinit int64 = 0
func ImageComparisonResultsEvent__clinit() int64 {
	if (ImageComparisonResultsEvent__sinit != 0) {
		return 0
	}
	ImageComparisonResultsEvent__sinit = 1
	AllBinaryEventObject__clinit()
	return 0
	return 0
}
func ImageComparisonResultsEvent__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageComparisonResultsEvent__init_2(this int64, p_anyType int64, p_imageComparisonInfo int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_imageComparisonInfo int64 = p_imageComparisonInfo
	_ = l_imageComparisonInfo
	AllBinaryEventObject__init_1(this, l_anyType)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResultsEvent__initFields(this)
	jm_setImageComparisonResult_1__hO(this, l_imageComparisonInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonResultsEvent__new_2(p_anyType int64, p_imageComparisonInfo int64) int64 {
	ImageComparisonResultsEvent__clinit()
	var this int64 = jnew(jcid_ImageComparisonResultsEvent, jsize_ImageComparisonResultsEvent)
	_ = this
	ImageComparisonResultsEvent__init_2(this, p_anyType, p_imageComparisonInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparisonResultsEvent__m_getImageComparisonResult_0(this int64) int64 {
	return ImageComparisonResultsEvent__uget_imageComparisonResult(this)
	return 0
	return 0
}
func ImageComparisonResultsEvent__m_setImageComparisonResult_1__pO(this int64, p_imageComparisonResult int64) int64 {
	var l_imageComparisonResult int64 = p_imageComparisonResult
	_ = l_imageComparisonResult
	ImageComparisonResultsEvent__uset_imageComparisonResult(this, l_imageComparisonResult)
	return 0
	return 0
}

