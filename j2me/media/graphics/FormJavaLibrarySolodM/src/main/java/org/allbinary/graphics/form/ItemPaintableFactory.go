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

// jclass ItemPaintableFactory extends ItemPaintable
var ItemPaintableFactory__sinit int64 = 0
var ItemPaintableFactory__sv_instance int64 = 0
func ItemPaintableFactory__sget_instance() int64 {
    ItemPaintableFactory__clinit()
    return ItemPaintableFactory__sv_instance
    return 0
}
func ItemPaintableFactory__sset_instance(v int64) int64 {
    ItemPaintableFactory__clinit()
    ItemPaintableFactory__sv_instance = v
    return v
    return 0
}
func ItemPaintableFactory__clinit() int64 {
    if (ItemPaintableFactory__sinit != 0) {
        return 0
    }
    ItemPaintableFactory__sinit = 1
    ItemPaintable__clinit()
    ItemPaintableFactory__sv_instance = ItemPaintableFactory__new_0()
    return 0
    return 0
}
func ItemPaintableFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ItemPaintableFactory__init_0(this int64) int64 {
    ItemPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ItemPaintableFactory__initFields(this)
    return 0
}
func ItemPaintableFactory__new_0() int64 {
    ItemPaintableFactory__clinit()
    var this int64 = jnew(jcid_ItemPaintableFactory, jsize_ItemPaintableFactory)
    _ = this
    ItemPaintableFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ItemPaintableFactory__s_getInstance_0() int64 {
    ItemPaintableFactory__clinit()
        return ItemPaintableFactory__sget_instance()
    return 0
    return 0
}
func ItemPaintableFactory__m_getInstanceItemPaintable_1__pO(this int64, p_paintableForm int64) int64 {
    var l_paintableForm int64 = p_paintableForm
    _ = l_paintableForm
        return ItemPaintableFactory__sget_instance()
    return 0
    return 0
}

