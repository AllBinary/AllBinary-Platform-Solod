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
// jpackage org.allbinary.game.collision.layer

// jclass AllBinaryCollisionManager extends Object
var AllBinaryCollisionManager__sinit int64 = 0
var AllBinaryCollisionManager__sv_allBinaryCollisionManager int64 = 0
func AllBinaryCollisionManager__sget_allBinaryCollisionManager() int64 {
    AllBinaryCollisionManager__clinit()
    return AllBinaryCollisionManager__sv_allBinaryCollisionManager
    return 0
}
func AllBinaryCollisionManager__sset_allBinaryCollisionManager(v int64) int64 {
    AllBinaryCollisionManager__clinit()
    AllBinaryCollisionManager__sv_allBinaryCollisionManager = v
    return v
    return 0
}
func AllBinaryCollisionManager__clinit() int64 {
    if (AllBinaryCollisionManager__sinit != 0) {
        return 0
    }
    AllBinaryCollisionManager__sinit = 1
    Object__clinit()
    AllBinaryCollisionManager__sv_allBinaryCollisionManager = AllBinaryCollisionManager__new_0()
    return 0
    return 0
}
func AllBinaryCollisionManager__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryCollisionManager__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryCollisionManager__initFields(this)
    return 0
    return 0
}
func AllBinaryCollisionManager__new_0() int64 {
    AllBinaryCollisionManager__clinit()
    var this int64 = jnew(jcid_AllBinaryCollisionManager, jsize_AllBinaryCollisionManager)
    _ = this
    AllBinaryCollisionManager__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryCollisionManager__s_getInstance_0() int64 {
    AllBinaryCollisionManager__clinit()
        return AllBinaryCollisionManager__sget_allBinaryCollisionManager()
    return 0
    return 0
}
func AllBinaryCollisionManager__m_process_3__pOOI(this int64, p_layerManager int64, p_collidableInterfaceCompositeInterface int64, p_startIndex int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
    var l_startIndex int64 = p_startIndex
    _ = l_startIndex
        var l_size int64 = jm_getSize_0(l_layerManager)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_startIndex + 1)
        _ = l_index
            var jfirst_N69978 bool = true
_ = jfirst_N69978
            for {
                if (!jfirst_N69978) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69978 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_collidableInterfaceCompositeInterface2 int64 = jm_getLayerAt_1__hI(l_layerManager, l_index)
            _ = l_collidableInterfaceCompositeInterface2
            if (jexc != 0) {
    break
    }
            jm_collide_3__hOOO__xLayerManager_CollidableInterfaceCompositeInterface_CollidableInterfaceCompositeInterface(this, l_layerManager, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface2)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryCollisionManager__m_collide_3__pOOO(this int64, p_layerManager int64, p_collidableInterfaceCompositeInterface int64, p_collidableInterfaceCompositeInterface2 int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
    var l_collidableInterfaceCompositeInterface2 int64 = p_collidableInterfaceCompositeInterface2
    _ = l_collidableInterfaceCompositeInterface2
        var l_collidableBase2 int64 = jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface2)
        _ = l_collidableBase2
        if (jexc != 0) {
    return 0
    }
        var l_collidableBase int64 = jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface)
        _ = l_collidableBase
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(l_collidableBase2, l_collidableInterfaceCompositeInterface)) {
            if jt(jm_isCollisionInterface_2__hOO__xCollidableCompositeLayer_CollidableInterfaceCompositeInterface(l_collidableBase, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface2)) {
                jm_collideInterface_2__hOO__xCollidableCompositeLayer_CollidableInterfaceCompositeInterface(l_collidableBase, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface2)
                if (jexc != 0) {
    return 0
    }
                jm_collideInterface_2__hOO__xCollidableCompositeLayer_CollidableInterfaceCompositeInterface(l_collidableBase2, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}

