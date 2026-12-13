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

// jclass LockableFormPaintableFactory extends ItemPaintableFactory
// jfield LockableFormPaintableFactory lockedIndex
var LockableFormPaintableFactory__sinit int64 = 0
func LockableFormPaintableFactory__clinit() int64 {
    if (LockableFormPaintableFactory__sinit != 0) {
        return 0
    }
    LockableFormPaintableFactory__sinit = 1
    ItemPaintableFactory__clinit()
    return 0
    return 0
}
func LockableFormPaintableFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func LockableFormPaintableFactory__init_1(this int64, p_lockedIndex int64) int64 {
    var l_lockedIndex int64 = p_lockedIndex
    _ = l_lockedIndex
    ItemPaintableFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LockableFormPaintableFactory__initFields(this)
        LockableFormPaintableFactory__uset_lockedIndex(this, l_lockedIndex)
    return 0
    return 0
}
func LockableFormPaintableFactory__new_1(p_lockedIndex int64) int64 {
    LockableFormPaintableFactory__clinit()
    var this int64 = jnew(jcid_LockableFormPaintableFactory, jsize_LockableFormPaintableFactory)
    _ = this
    LockableFormPaintableFactory__init_1(this, p_lockedIndex)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LockableFormPaintableFactory__m_getInstanceItemPaintable_1__pO(this int64, p_paintableForm int64) int64 {
    var l_paintableForm int64 = p_paintableForm
    _ = l_paintableForm
        return LockablePaintable__new_1(LockableFormPaintableFactory__uget_lockedIndex(this))
    return 0
    return 0
}

