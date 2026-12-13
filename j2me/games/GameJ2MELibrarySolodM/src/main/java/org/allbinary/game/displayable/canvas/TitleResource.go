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
// jpackage org.allbinary.game.displayable.canvas

// jclass TitleResource extends Object
var TitleResource__sinit int64 = 0
var TitleResource__sv_RESOURCE_TITLE int64 = 0
func TitleResource__sget_RESOURCE_TITLE() int64 {
    TitleResource__clinit()
    return TitleResource__sv_RESOURCE_TITLE
    return 0
}
func TitleResource__sset_RESOURCE_TITLE(v int64) int64 {
    TitleResource__clinit()
    TitleResource__sv_RESOURCE_TITLE = v
    return v
    return 0
}
func TitleResource__clinit() int64 {
    if (TitleResource__sinit != 0) {
        return 0
    }
    TitleResource__sinit = 1
    Object__clinit()
    TitleResource__sv_RESOURCE_TITLE = jr_literal(&jls_e86ac279e87e, "/title_sprite_100_by_100.png")
    return 0
    return 0
}
func TitleResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TitleResource__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TitleResource__initFields(this)
    return 0
}
func TitleResource__new_0() int64 {
    TitleResource__clinit()
    var this int64 = jnew(jcid_TitleResource, jsize_TitleResource)
    _ = this
    TitleResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_e86ac279e87e int64 = 0

