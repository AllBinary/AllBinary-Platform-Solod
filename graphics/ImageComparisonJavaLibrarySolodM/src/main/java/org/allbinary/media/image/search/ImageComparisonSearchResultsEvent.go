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
// jpackage org.allbinary.media.image.search
// jclass ImageComparisonSearchResultsEvent extends AllBinaryEventObject
// jfield ImageComparisonSearchResultsEvent imageComparisonSearch
var ImageComparisonSearchResultsEvent__sinit int64 = 0
func ImageComparisonSearchResultsEvent__clinit() int64 {
	if (ImageComparisonSearchResultsEvent__sinit != 0) {
		return 0
	}
	ImageComparisonSearchResultsEvent__sinit = 1
	AllBinaryEventObject__clinit()
	return 0
	return 0
}
func ImageComparisonSearchResultsEvent__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageComparisonSearchResultsEvent__init_2(this int64, p_anyType int64, p_imageComparisonSearch int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_imageComparisonSearch int64 = p_imageComparisonSearch
	_ = l_imageComparisonSearch
	AllBinaryEventObject__init_1(this, l_anyType)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearchResultsEvent__initFields(this)
	jm_setImageComparisonSearch_1__hO(this, l_imageComparisonSearch)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonSearchResultsEvent__new_2(p_anyType int64, p_imageComparisonSearch int64) int64 {
	ImageComparisonSearchResultsEvent__clinit()
	var this int64 = jnew(jcid_ImageComparisonSearchResultsEvent, jsize_ImageComparisonSearchResultsEvent)
	_ = this
	ImageComparisonSearchResultsEvent__init_2(this, p_anyType, p_imageComparisonSearch)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparisonSearchResultsEvent__m_getImageComparisonSearch_0(this int64) int64 {
	return ImageComparisonSearchResultsEvent__uget_imageComparisonSearch(this)
	return 0
	return 0
}
func ImageComparisonSearchResultsEvent__m_setImageComparisonSearch_1__pO(this int64, p_imageComparisonSearch int64) int64 {
	var l_imageComparisonSearch int64 = p_imageComparisonSearch
	_ = l_imageComparisonSearch
	ImageComparisonSearchResultsEvent__uset_imageComparisonSearch(this, l_imageComparisonSearch)
	return 0
	return 0
}

