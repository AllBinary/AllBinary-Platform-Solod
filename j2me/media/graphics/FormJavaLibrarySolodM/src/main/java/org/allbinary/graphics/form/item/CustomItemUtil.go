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
// jpackage org.allbinary.graphics.form.item

// jclass CustomItemUtil extends Object
// jfield CustomItemUtil CUSTOM_ITEM_ARRAY
var CustomItemUtil__sinit int64 = 0
var CustomItemUtil__sv_instance int64 = 0
func CustomItemUtil__sget_instance() int64 {
    CustomItemUtil__clinit()
    return CustomItemUtil__sv_instance
    return 0
}
func CustomItemUtil__sset_instance(v int64) int64 {
    CustomItemUtil__clinit()
    CustomItemUtil__sv_instance = v
    return v
    return 0
}
func CustomItemUtil__clinit() int64 {
    if (CustomItemUtil__sinit != 0) {
        return 0
    }
    CustomItemUtil__sinit = 1
    Object__clinit()
    CustomItemUtil__sv_instance = CustomItemUtil__new_0()
    return 0
    return 0
}
func CustomItemUtil__initFields(this int64) int64 {
    CustomItemUtil__uset_CUSTOM_ITEM_ARRAY(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomItemUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CustomItemUtil__initFields(this)
    return 0
}
func CustomItemUtil__new_0() int64 {
    CustomItemUtil__clinit()
    var this int64 = jnew(jcid_CustomItemUtil, jsize_CustomItemUtil)
    _ = this
    CustomItemUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomItemUtil__s_getInstance_0() int64 {
    CustomItemUtil__clinit()
        return CustomItemUtil__sget_instance()
    return 0
    return 0
}

