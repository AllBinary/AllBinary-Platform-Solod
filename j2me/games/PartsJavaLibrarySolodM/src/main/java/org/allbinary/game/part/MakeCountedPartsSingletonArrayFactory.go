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

// jclass MakeCountedPartsSingletonArrayFactory extends Object
// jfield MakeCountedPartsSingletonArrayFactory logUtil list
var MakeCountedPartsSingletonArrayFactory__sinit int64 = 0
var MakeCountedPartsSingletonArrayFactory__sv_instance int64 = 0
func MakeCountedPartsSingletonArrayFactory__sget_instance() int64 {
    MakeCountedPartsSingletonArrayFactory__clinit()
    return MakeCountedPartsSingletonArrayFactory__sv_instance
    return 0
}
func MakeCountedPartsSingletonArrayFactory__sset_instance(v int64) int64 {
    MakeCountedPartsSingletonArrayFactory__clinit()
    MakeCountedPartsSingletonArrayFactory__sv_instance = v
    return v
    return 0
}
func MakeCountedPartsSingletonArrayFactory__clinit() int64 {
    if (MakeCountedPartsSingletonArrayFactory__sinit != 0) {
        return 0
    }
    MakeCountedPartsSingletonArrayFactory__sinit = 1
    Object__clinit()
    MakeCountedPartsSingletonArrayFactory__sv_instance = MakeCountedPartsSingletonArrayFactory__new_0()
    return 0
    return 0
}
func MakeCountedPartsSingletonArrayFactory__initFields(this int64) int64 {
    MakeCountedPartsSingletonArrayFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MakeCountedPartsSingletonArrayFactory__uset_list(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MakeCountedPartsSingletonArrayFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MakeCountedPartsSingletonArrayFactory__initFields(this)
    return 0
}
func MakeCountedPartsSingletonArrayFactory__new_0() int64 {
    MakeCountedPartsSingletonArrayFactory__clinit()
    var this int64 = jnew(jcid_MakeCountedPartsSingletonArrayFactory, jsize_MakeCountedPartsSingletonArrayFactory)
    _ = this
    MakeCountedPartsSingletonArrayFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MakeCountedPartsSingletonArrayFactory__s_getInstance_0() int64 {
    MakeCountedPartsSingletonArrayFactory__clinit()
        return MakeCountedPartsSingletonArrayFactory__sget_instance()
    return 0
    return 0
}
func MakeCountedPartsSingletonArrayFactory__m_getUpdated_1__pA(this int64, p_partInterfaceArray int64) int64 {
    var l_partInterfaceArray int64 = p_partInterfaceArray
    _ = l_partInterfaceArray
        MakeCountedPartsSingletonArrayFactory__uset_list(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69594 bool = true
_ = jfirst_N69594
            for {
                if (!jfirst_N69594) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69594 = false
                if (!jt(jb(l_index < jr_alen(l_partInterfaceArray)))) {
                    break
                }
            jm_add_1__hO(MakeCountedPartsSingletonArrayFactory__uget_list(this), jr_aget(l_partInterfaceArray, l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_countedBasicArrayList int64 = jm_getList_0(CountedPickedUpLayerInterfaceFactoryPool__s_getInstance_0())
        _ = l_countedBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_layerInterfaceFactoryInterface int64 = 0
        _ = l_layerInterfaceFactoryInterface
        var l_size int64 = jm_size_0(l_countedBasicArrayList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69846 bool = true
_ = jfirst_N69846
            for {
                if (!jfirst_N69846) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69846 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_layerInterfaceFactoryInterface = jr_aget(jgetf_objectArray(l_countedBasicArrayList), l_index)
            if (jexc != 0) {
    break
    }
            jm_add_1__hO__xCountedLayerInterfaceFactoryPart(MakeCountedPartsSingletonArrayFactory__uget_list(this), CountedLayerInterfaceFactoryPart__new_2(0, l_layerInterfaceFactoryInterface))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2dfd8ce31527, "Total Parts: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(MakeCountedPartsSingletonArrayFactory__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fc4302e6d91b, " Counted: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_countedBasicArrayList))
        if (jexc != 0) {
    return 0
    }
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(MakeCountedPartsSingletonArrayFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        var l_newPartInterfaceArray int64 = jr_newArray(jm_size_0(MakeCountedPartsSingletonArrayFactory__uget_list(this)))
        _ = l_newPartInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_newSize int64 = jr_alen(l_newPartInterfaceArray)
        _ = l_newSize
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70449 bool = true
_ = jfirst_N70449
            for {
                if (!jfirst_N70449) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70449 = false
                if (!jt(jb(l_index < l_newSize))) {
                    break
                }
            jr_aset(l_newPartInterfaceArray, l_index, jm_get_1__hI(MakeCountedPartsSingletonArrayFactory__uget_list(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_newPartInterfaceArray
    return 0
    return 0
}
var jls_2dfd8ce31527 int64 = 0
var jls_fc4302e6d91b int64 = 0

