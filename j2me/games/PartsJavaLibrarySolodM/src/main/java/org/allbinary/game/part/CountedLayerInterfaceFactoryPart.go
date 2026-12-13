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
// jpackage org.allbinary.game.part

// jclass CountedLayerInterfaceFactoryPart extends Object implements PartInterface UpdateMyFontInterface
// jfield CountedLayerInterfaceFactoryPart updateMyFontProcessor myFontProcessor animationInterface total totalString xOffset countedPickedUpLayerInterfaceFactory primitiveLongUtil
var CountedLayerInterfaceFactoryPart__sinit int64 = 0
var CountedLayerInterfaceFactoryPart__sv_NULL_COUNTED_LAYER_INTERFACE_FACTORY int64 = 0
func CountedLayerInterfaceFactoryPart__sget_NULL_COUNTED_LAYER_INTERFACE_FACTORY() int64 {
    CountedLayerInterfaceFactoryPart__clinit()
    return CountedLayerInterfaceFactoryPart__sv_NULL_COUNTED_LAYER_INTERFACE_FACTORY
    return 0
}
func CountedLayerInterfaceFactoryPart__sset_NULL_COUNTED_LAYER_INTERFACE_FACTORY(v int64) int64 {
    CountedLayerInterfaceFactoryPart__clinit()
    CountedLayerInterfaceFactoryPart__sv_NULL_COUNTED_LAYER_INTERFACE_FACTORY = v
    return v
    return 0
}
func CountedLayerInterfaceFactoryPart__clinit() int64 {
    if (CountedLayerInterfaceFactoryPart__sinit != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__sinit = 1
    Object__clinit()
    CountedLayerInterfaceFactoryPart__sv_NULL_COUNTED_LAYER_INTERFACE_FACTORY = CountedLayerInterfaceFactoryPart__new_2(0, CountedPickedUpLayerInterfaceFactory__sget_NULL_COUNTED_PICKUP_LAYER_FACTORY())
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__initFields(this int64) int64 {
    CountedLayerInterfaceFactoryPart__uset_updateMyFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__uset_myFontProcessor(this, CountedLayerInterfaceFactoryPart__uget_updateMyFontProcessor(this))
    if (jexc != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__uset_animationInterface(this, jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0))
    if (jexc != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__uset_totalString(this, jgetf_NULL_CHAR_ARRAY(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__uset_countedPickedUpLayerInterfaceFactory(this, CountedPickedUpLayerInterfaceFactory__sget_NULL_COUNTED_PICKUP_LAYER_FACTORY())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__init_2(this int64, p_total int64, p_countedPickedUpLayerInterfaceFactory int64) int64 {
    var l_total int64 = p_total
    _ = l_total
    var l_countedPickedUpLayerInterfaceFactory int64 = p_countedPickedUpLayerInterfaceFactory
    _ = l_countedPickedUpLayerInterfaceFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CountedLayerInterfaceFactoryPart__initFields(this)
        CountedLayerInterfaceFactoryPart__uset_primitiveLongUtil(this, PrimitiveLongUtil__s_createPowerOfTen_1__hI(1000))
        if (jexc != 0) {
    return 0
    }
        jm_init_2__hIO__xint_CountedPickedUpLayerInterfaceFactory(this, l_total, l_countedPickedUpLayerInterfaceFactory)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__new_2(p_total int64, p_countedPickedUpLayerInterfaceFactory int64) int64 {
    CountedLayerInterfaceFactoryPart__clinit()
    var this int64 = jnew(jcid_CountedLayerInterfaceFactoryPart, jsize_CountedLayerInterfaceFactoryPart)
    _ = this
    CountedLayerInterfaceFactoryPart__init_2(this, p_total, p_countedPickedUpLayerInterfaceFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CountedLayerInterfaceFactoryPart__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        jm_setXOffset_1__hI(this, ji(jm_charsWidth_3__hAII(l_font, CountedLayerInterfaceFactoryPart__uget_totalString(this), 0, jm_getCurrentTotalDigits_0(CountedLayerInterfaceFactoryPart__uget_primitiveLongUtil(this))) + (jishr(jm_getSize_0(l_font), 1))))
        if (jexc != 0) {
    return 0
    }
        CountedLayerInterfaceFactoryPart__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_init_2__pIO(this int64, p_total int64, p_countedPickedUpLayerInterfaceFactory int64) int64 {
    var l_total int64 = p_total
    _ = l_total
    var l_countedPickedUpLayerInterfaceFactory int64 = p_countedPickedUpLayerInterfaceFactory
    _ = l_countedPickedUpLayerInterfaceFactory
        jm_setCountedPickedUpLayerInterfaceFactory_1__hO__xCountedPickedUpLayerInterfaceFactory(this, l_countedPickedUpLayerInterfaceFactory)
        if (jexc != 0) {
    return 0
    }
        CountedLayerInterfaceFactoryPart__uset_total(this, l_total)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getInstance_4__pOIII(this int64, p_hashtable int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        if jt(jb(CountedLayerInterfaceFactoryPart__uget_total(this) > 0)) {
            jm_setTotal_1__hI(this, ji(CountedLayerInterfaceFactoryPart__uget_total(this) - 1))
            if (jexc != 0) {
    return 0
    }
            return jm_getNextInstance_4__hOIII__xABHashtable_int_int_int(jm_getCountedPickedUpLayerInterfaceFactory_0(this), l_hashtable, l_x, l_y, l_z)
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_8dcea423b8d8, "No more left. Could use a listener to automatically remove")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getTotal_0(this int64) int64 {
        return CountedLayerInterfaceFactoryPart__uget_total(this)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_setTotal_1__pI(this int64, p_total int64) int64 {
    var l_total int64 = p_total
    _ = l_total
        CountedLayerInterfaceFactoryPart__uset_total(this, l_total)
        CountedLayerInterfaceFactoryPart__uset_totalString(this, jm_getCharArray_1__hI(CountedLayerInterfaceFactoryPart__uget_primitiveLongUtil(this), l_total))
        if (jexc != 0) {
    return 0
    }
        CountedLayerInterfaceFactoryPart__uset_myFontProcessor(this, CountedLayerInterfaceFactoryPart__uget_updateMyFontProcessor(this))
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_process_1__hO__xGraphics(CountedLayerInterfaceFactoryPart__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_paintThreed_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getAnimationInterface_0(this int64) int64 {
        return CountedLayerInterfaceFactoryPart__uget_animationInterface(this)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_setAnimationInterface_1__pO(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        CountedLayerInterfaceFactoryPart__uset_animationInterface(this, l_animationInterface)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getXOffset_0(this int64) int64 {
        return CountedLayerInterfaceFactoryPart__uget_xOffset(this)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_setXOffset_1__pI(this int64, p_totalStringWidth int64) int64 {
    var l_totalStringWidth int64 = p_totalStringWidth
    _ = l_totalStringWidth
        CountedLayerInterfaceFactoryPart__uset_xOffset(this, l_totalStringWidth)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getTotalString_0(this int64) int64 {
        return CountedLayerInterfaceFactoryPart__uget_totalString(this)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_getCountedPickedUpLayerInterfaceFactory_0(this int64) int64 {
        return CountedLayerInterfaceFactoryPart__uget_countedPickedUpLayerInterfaceFactory(this)
    return 0
    return 0
}
func CountedLayerInterfaceFactoryPart__m_setCountedPickedUpLayerInterfaceFactory_1__pO(this int64, p_countedPickedUpLayerInterfaceFactory int64) int64 {
    var l_countedPickedUpLayerInterfaceFactory int64 = p_countedPickedUpLayerInterfaceFactory
    _ = l_countedPickedUpLayerInterfaceFactory
        CountedLayerInterfaceFactoryPart__uset_countedPickedUpLayerInterfaceFactory(this, l_countedPickedUpLayerInterfaceFactory)
    return 0
    return 0
}
var jls_8dcea423b8d8 int64 = 0

