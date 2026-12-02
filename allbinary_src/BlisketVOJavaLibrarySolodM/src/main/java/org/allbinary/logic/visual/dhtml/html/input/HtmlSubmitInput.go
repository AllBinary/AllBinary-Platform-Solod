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
// jpackage org.allbinary.logic.visual.dhtml.html.input
// jclass HtmlSubmitInput extends HtmlValueInput
var HtmlSubmitInput__sinit int64 = 0
func HtmlSubmitInput__clinit() int64 {
	if (HtmlSubmitInput__sinit != 0) {
		return 0
	}
	HtmlSubmitInput__sinit = 1
	HtmlValueInput__clinit()
	return 0
	return 0
}
func HtmlSubmitInput__initFields(this int64) int64 {
	return 0
	return 0
}
func HtmlSubmitInput__init_4(this int64, p_before int64, p_name int64, p_value int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_name int64 = p_name
	_ = l_name
	var l_value int64 = p_value
	_ = l_value
	var l_after int64 = p_after
	_ = l_after
	HtmlValueInput__init_5(this, l_before, jgetf_SUBMIT(HtmlInputData__s_getInstance_0()), l_name, l_value, l_after)
	if (jexc != 0) {
		return 0
	}
	HtmlSubmitInput__initFields(this)
	return 0
	return 0
}
func HtmlSubmitInput__new_4(p_before int64, p_name int64, p_value int64, p_after int64) int64 {
	HtmlSubmitInput__clinit()
	var this int64 = jnew(jcid_HtmlSubmitInput, jsize_HtmlSubmitInput)
	_ = this
	HtmlSubmitInput__init_4(this, p_before, p_name, p_value, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

