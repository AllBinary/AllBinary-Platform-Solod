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
// jpackage org.allbinary.logic.util.cache

// jclass AbstractArrayListPool extends Object implements PoolInterface
// jfield AbstractArrayListPool commonStrings buffers cacheableInterfaceFactoryInterface
var AbstractArrayListPool__sinit int64 = 0
func AbstractArrayListPool__clinit() int64 {
    if (AbstractArrayListPool__sinit != 0) {
        return 0
    }
    AbstractArrayListPool__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AbstractArrayListPool__initFields(this int64) int64 {
    AbstractArrayListPool__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AbstractArrayListPool__uset_buffers(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbstractArrayListPool__init_1(this int64, p_cacheableInterfaceFactoryInterface int64) int64 {
    var l_cacheableInterfaceFactoryInterface int64 = p_cacheableInterfaceFactoryInterface
    _ = l_cacheableInterfaceFactoryInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AbstractArrayListPool__initFields(this)
        AbstractArrayListPool__uset_cacheableInterfaceFactoryInterface(this, l_cacheableInterfaceFactoryInterface)
    return 0
    return 0
}
func AbstractArrayListPool__new_1(p_cacheableInterfaceFactoryInterface int64) int64 {
    AbstractArrayListPool__clinit()
    var this int64 = jnew(jcid_AbstractArrayListPool, jsize_AbstractArrayListPool)
    _ = this
    AbstractArrayListPool__init_1(this, p_cacheableInterfaceFactoryInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbstractArrayListPool__m_clear_0(this int64) int64 {
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(AbstractArrayListPool__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AbstractArrayListPool__m_remove_1__pO(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(AbstractArrayListPool__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AbstractArrayListPool__m_add_1__pO(this int64, p_cacheableInterface int64) int64 {
    var l_cacheableInterface int64 = p_cacheableInterface
    _ = l_cacheableInterface
        jm_add_1__hO__xCacheableInterface(AbstractArrayListPool__uget_buffers(this), l_cacheableInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AbstractArrayListPool__m_addArray_1__pA(this int64, p_cacheableInterfaces int64) int64 {
    var l_cacheableInterfaces int64 = p_cacheableInterfaces
    _ = l_cacheableInterfaces
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67341 bool = true
_ = jfirst_N67341
            for {
                if (!jfirst_N67341) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67341 = false
                if (!jt(jb(l_index < jr_alen(l_cacheableInterfaces)))) {
                    break
                }
            jm_add_1__hO(AbstractArrayListPool__uget_buffers(this), jr_aget(l_cacheableInterfaces, l_index))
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

