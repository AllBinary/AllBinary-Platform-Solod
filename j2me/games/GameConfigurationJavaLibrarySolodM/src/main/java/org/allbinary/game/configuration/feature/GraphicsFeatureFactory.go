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
// jpackage org.allbinary.game.configuration.feature

// jclass GraphicsFeatureFactory extends Object
// jfield GraphicsFeatureFactory NONE TRANSPARENT_IMAGE_CREATION IMAGE_GRAPHICS IMAGE_ROTATION_ON_THE_FLY IMAGE_TO_ARRAY_GRAPHICS SPRITE_QUARTER_ROTATION_GRAPHICS SPRITE_FULL_GRAPHICS VECTOR_GRAPHICS VECTOR_TO_IMAGE_GRAPHICS
var GraphicsFeatureFactory__sinit int64 = 0
var GraphicsFeatureFactory__sv_instance int64 = 0
func GraphicsFeatureFactory__sget_instance() int64 {
    GraphicsFeatureFactory__clinit()
    return GraphicsFeatureFactory__sv_instance
    return 0
}
func GraphicsFeatureFactory__sset_instance(v int64) int64 {
    GraphicsFeatureFactory__clinit()
    GraphicsFeatureFactory__sv_instance = v
    return v
    return 0
}
func GraphicsFeatureFactory__clinit() int64 {
    if (GraphicsFeatureFactory__sinit != 0) {
        return 0
    }
    GraphicsFeatureFactory__sinit = 1
    Object__clinit()
    GraphicsFeatureFactory__sv_instance = GraphicsFeatureFactory__new_0()
    return 0
    return 0
}
func GraphicsFeatureFactory__initFields(this int64) int64 {
    GraphicsFeatureFactory__uset_NONE(this, GraphicsFeature__new_1(jgetf_NULL_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_TRANSPARENT_IMAGE_CREATION(this, GraphicsFeature__new_1(jr_literal(&jls_6a33cdd2d5e4, "Transparent Image Creation")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_IMAGE_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_b78183574edd, "Image Graphics")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_IMAGE_ROTATION_ON_THE_FLY(this, GraphicsFeature__new_1(jr_literal(&jls_b352f4a67cf3, "Image Rotated On The Fly")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_IMAGE_TO_ARRAY_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_519ecbd823d6, "Image To Array Graphics")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_SPRITE_QUARTER_ROTATION_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_f53b7a267384, "Sprite Quarter Rotation Graphics")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_SPRITE_FULL_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_db7787afc77a, "Sprite Full Rotation Graphics")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_VECTOR_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_f3719c25cda5, "BasicArrayList Graphics")))
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__uset_VECTOR_TO_IMAGE_GRAPHICS(this, GraphicsFeature__new_1(jr_literal(&jls_8278873ca40a, "BasicArrayList To Image Graphics")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GraphicsFeatureFactory__s_getInstance_0() int64 {
    GraphicsFeatureFactory__clinit()
        return GraphicsFeatureFactory__sget_instance()
    return 0
    return 0
}
func GraphicsFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GraphicsFeatureFactory__initFields(this)
    return 0
    return 0
}
func GraphicsFeatureFactory__new_0() int64 {
    GraphicsFeatureFactory__clinit()
    var this int64 = jnew(jcid_GraphicsFeatureFactory, jsize_GraphicsFeatureFactory)
    _ = this
    GraphicsFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_6a33cdd2d5e4 int64 = 0
var jls_b78183574edd int64 = 0
var jls_b352f4a67cf3 int64 = 0
var jls_519ecbd823d6 int64 = 0
var jls_f53b7a267384 int64 = 0
var jls_db7787afc77a int64 = 0
var jls_f3719c25cda5 int64 = 0
var jls_8278873ca40a int64 = 0

