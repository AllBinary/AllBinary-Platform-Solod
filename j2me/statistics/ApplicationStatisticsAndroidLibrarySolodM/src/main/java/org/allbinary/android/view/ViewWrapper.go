//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.android.view
// jclass ViewWrapper extends BaseViewWrapper
// jfield ViewWrapper view
var ViewWrapper__sinit int64 = 0
func ViewWrapper__clinit() int64 {
	if (ViewWrapper__sinit != 0) {
		return 0
	}
	ViewWrapper__sinit = 1
	BaseViewWrapper__clinit()
	return 0
	return 0
}
func ViewWrapper__initFields(this int64) int64 {
	return 0
	return 0
}
func ViewWrapper__init_1(this int64, p_view int64) int64 {
	var l_view int64 = p_view
	_ = l_view
	BaseViewWrapper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ViewWrapper__initFields(this)
	ViewWrapper__uset_view(this, l_view)
	return 0
	return 0
}
func ViewWrapper__new_1(p_view int64) int64 {
	ViewWrapper__clinit()
	var this int64 = jnew(jcid_ViewWrapper, jsize_ViewWrapper)
	_ = this
	ViewWrapper__init_1(this, p_view)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ViewWrapper__m_invalidate_0(this int64) int64 {
	jm_invalidate_0(ViewWrapper__uget_view(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ViewWrapper__m_postInvalidate_0(this int64) int64 {
	jm_postInvalidate_0(ViewWrapper__uget_view(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

