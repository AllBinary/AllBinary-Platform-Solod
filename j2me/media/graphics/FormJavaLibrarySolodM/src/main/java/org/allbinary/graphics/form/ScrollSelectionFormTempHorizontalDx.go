//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form

// jclass ScrollSelectionFormTempHorizontalDx extends ItemIndexDx
// jfield ScrollSelectionFormTempHorizontalDx scrollSelectionForm
var ScrollSelectionFormTempHorizontalDx__sinit int64 = 0
func ScrollSelectionFormTempHorizontalDx__clinit() int64 {
    if (ScrollSelectionFormTempHorizontalDx__sinit != 0) {
        return 0
    }
    ScrollSelectionFormTempHorizontalDx__sinit = 1
    ItemIndexDx__clinit()
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalDx__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalDx__init_1(this int64, p_scrollSelectionForm int64) int64 {
    var l_scrollSelectionForm int64 = p_scrollSelectionForm
    _ = l_scrollSelectionForm
    ItemIndexDx__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScrollSelectionFormTempHorizontalDx__initFields(this)
        ScrollSelectionFormTempHorizontalDx__uset_scrollSelectionForm(this, l_scrollSelectionForm)
    return 0
    return 0
}
func ScrollSelectionFormTempHorizontalDx__new_1(p_scrollSelectionForm int64) int64 {
    ScrollSelectionFormTempHorizontalDx__clinit()
    var this int64 = jnew(jcid_ScrollSelectionFormTempHorizontalDx, jsize_ScrollSelectionFormTempHorizontalDx)
    _ = this
    ScrollSelectionFormTempHorizontalDx__init_1(this, p_scrollSelectionForm)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollSelectionFormTempHorizontalDx__m_getDx_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return jm_getSelectedIndexForPointTempHorizontalDx_4__hIOII__xint_ABCustomItem_int_int(ScrollSelectionFormTempHorizontalDx__uget_scrollSelectionForm(this), l_index, l_item, l_dx, l_dy)
    return 0
    return 0
}

