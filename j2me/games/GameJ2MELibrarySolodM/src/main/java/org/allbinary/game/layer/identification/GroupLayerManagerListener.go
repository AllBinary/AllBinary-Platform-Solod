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
// jpackage org.allbinary.game.layer.identification

// jclass GroupLayerManagerListener extends LayerManagerEventListener
// jfield GroupLayerManagerListener logUtil list
var GroupLayerManagerListener__sinit int64 = 0
var GroupLayerManagerListener__sv_SINGLETON int64 = 0
func GroupLayerManagerListener__sget_SINGLETON() int64 {
    GroupLayerManagerListener__clinit()
    return GroupLayerManagerListener__sv_SINGLETON
    return 0
}
func GroupLayerManagerListener__sset_SINGLETON(v int64) int64 {
    GroupLayerManagerListener__clinit()
    GroupLayerManagerListener__sv_SINGLETON = v
    return v
    return 0
}
func GroupLayerManagerListener__clinit() int64 {
    if (GroupLayerManagerListener__sinit != 0) {
        return 0
    }
    GroupLayerManagerListener__sinit = 1
    LayerManagerEventListener__clinit()
    GroupLayerManagerListener__sv_SINGLETON = GroupLayerManagerListener__new_0()
    return 0
    return 0
}
func GroupLayerManagerListener__initFields(this int64) int64 {
    GroupLayerManagerListener__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GroupLayerManagerListener__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GroupLayerManagerListener__s_getInstance_0() int64 {
    GroupLayerManagerListener__clinit()
        return GroupLayerManagerListener__sget_SINGLETON()
    return 0
    return 0
}
func GroupLayerManagerListener__init_0(this int64) int64 {
    LayerManagerEventListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GroupLayerManagerListener__initFields(this)
        jm_addListener_1__hO(LayerManagerEventHandler__s_getInstance_0(), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GroupLayerManagerListener__new_0() int64 {
    GroupLayerManagerListener__clinit()
    var this int64 = jnew(jcid_GroupLayerManagerListener, jsize_GroupLayerManagerListener)
    _ = this
    GroupLayerManagerListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GroupLayerManagerListener__m_clear_0(this int64) int64 {
        var l_groupList int64 = 0
        _ = l_groupList
        var l_size int64 = jm_size_0(GroupLayerManagerListener__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N71357 bool = true
_ = jfirst_N71357
            for {
                if (!jfirst_N71357) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N71357 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_groupList = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_index)
            if (jexc != 0) {
    break
    }
            jm_clear_0(l_groupList)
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
func GroupLayerManagerListener__m_getGroupSizeFromInterface_1__pO(this int64, p_groupInterfaceCompositeInterface int64) int64 {
    var l_groupInterfaceCompositeInterface int64 = p_groupInterfaceCompositeInterface
    _ = l_groupInterfaceCompositeInterface
        var l_groupInterfaceArray int64 = jm_getGroupInterface_0(l_groupInterfaceCompositeInterface)
        _ = l_groupInterfaceArray
        if (jexc != 0) {
    return 0
    }
        return jm_getGroupSize_1__hO(this, jr_aget(l_groupInterfaceArray, 0))
    return 0
    return 0
}
func GroupLayerManagerListener__m_getGroupSize_1__pO(this int64, p_groupInterface int64) int64 {
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
        var l_id int64 = jm_getGroupId_0(l_groupInterface)
        _ = l_id
        if (jexc != 0) {
    return 0
    }
        return jm_getGroupSizeById_1__hI(this, l_id)
    return 0
    return 0
}
func GroupLayerManagerListener__m_getList_1__pO(this int64, p_groupInterface int64) int64 {
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
        var l_id int64 = jm_getGroupId_0(l_groupInterface)
        _ = l_id
        if (jexc != 0) {
    return 0
    }
        return jm_getListById_1__hI(this, l_id)
    return 0
    return 0
}
func GroupLayerManagerListener__m_getListById_1__pI(this int64, p_groupId int64) int64 {
    var l_groupId int64 = p_groupId
    _ = l_groupId
        var l_groupList int64 = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_groupId)
        _ = l_groupList
        if (jexc != 0) {
    return 0
    }
        return l_groupList
    return 0
    return 0
}
func GroupLayerManagerListener__m_getGroupSizeById_1__pI(this int64, p_groupId int64) int64 {
    var l_groupId int64 = p_groupId
    _ = l_groupId
        var l_groupList int64 = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_groupId)
        _ = l_groupList
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_groupList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        return l_size
    return 0
    return 0
}
func GroupLayerManagerListener__m_areAllOtherGroupsEmpty_1__pO(this int64, p_groupInterface int64) int64 {
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
        var l_id int64 = jm_getGroupId_0(l_groupInterface)
        _ = l_id
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(GroupLayerManagerListener__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N72390 bool = true
_ = jfirst_N72390
            for {
                if (!jfirst_N72390) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N72390 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(l_id != l_index)) {
                var l_groupSize int64 = jm_getGroupSizeById_1__hI(this, l_index)
                _ = l_groupSize
                if (jexc != 0) {
    break
    }
                if jt(jb(l_groupSize != 0)) {
                    jm_putF_3__hSOS(GroupLayerManagerListener__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_d6e048531c93, "Group Size: ")), l_groupSize)), this, jr_literal(&jls_8bc4683bdce0, "areAllOtherGroupsEmpty"))
                    if (jexc != 0) {
    break
    }
                    return 0
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func GroupLayerManagerListener__m_isIdInList_2__pIO(this int64, p_id int64, p_excludeGroupList int64) int64 {
    var l_id int64 = p_id
    _ = l_id
    var l_excludeGroupList int64 = p_excludeGroupList
    _ = l_excludeGroupList
        var l_size int64 = jm_size_0(l_excludeGroupList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_groupInterfaceArray int64 = 0
        _ = l_groupInterfaceArray
        var l_groupInterface int64 = 0
        _ = l_groupInterface
        var l_groupId int64 = 0
        _ = l_groupId
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N72862 bool = true
_ = jfirst_N72862
            for {
                if (!jfirst_N72862) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N72862 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_groupInterfaceArray = jr_aget(jgetf_objectArray(l_excludeGroupList), l_index)
            if (jexc != 0) {
    break
    }
            var l_size2 int64 = jr_alen(l_groupInterfaceArray)
            _ = l_size2
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N72978 bool = true
_ = jfirst_N72978
                for {
                    if (!jfirst_N72978) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N72978 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                l_groupInterface = jr_aget(l_groupInterfaceArray, l_index2)
                if (jexc != 0) {
    break
    }
                l_groupId = jm_getGroupId_0(l_groupInterface)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_groupId == l_id)) {
                    return 1
                }
                }
            }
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
    return 0
}
func GroupLayerManagerListener__m_areAllOtherGroupsLessThan_2__pOI(this int64, p_excludeGroupList int64, p_maxSize int64) int64 {
    var l_excludeGroupList int64 = p_excludeGroupList
    _ = l_excludeGroupList
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
        var l_size int64 = jm_size_0(GroupLayerManagerListener__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N73379 bool = true
_ = jfirst_N73379
            for {
                if (!jfirst_N73379) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N73379 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jnot(jm_isIdInList_2__hIO__xint_BasicArrayList(this, l_index, l_excludeGroupList))) {
                var l_groupSize int64 = jm_getGroupSizeById_1__hI(this, l_index)
                _ = l_groupSize
                if (jexc != 0) {
    break
    }
                if jt(jb(l_groupSize >= l_maxSize)) {
                    return 0
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func GroupLayerManagerListener__m_init_1__pI(this int64, p_total int64) int64 {
    var l_total int64 = p_total
    _ = l_total
        for jt(jb(jm_size_0(GroupLayerManagerListener__uget_list(this)) <= ji(l_total + 1))) {
            jm_add_1__hO__xBasicArrayListD(GroupLayerManagerListener__uget_list(this), BasicArrayListD__new_0())
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GroupLayerManagerListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GroupLayerManagerListener__m_onCreateLayerManagerEvent_1__pO(this int64, p_layerManagerEvent int64) int64 {
    var l_layerManagerEvent int64 = p_layerManagerEvent
    _ = l_layerManagerEvent
        var l_layerInterface int64 = jm_getLayerInterface_0(l_layerManagerEvent)
        _ = l_layerInterface
        if (jexc != 0) {
    return 0
    }
        var l_groupInterfaceArray int64 = jm_getGroupInterface_0(l_layerInterface)
        _ = l_groupInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_groupInterfaceArray)
        _ = l_size
        var l_id int64 = 0
        _ = l_id
        var l_groupList int64 = 0
        _ = l_groupList
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N74131 bool = true
_ = jfirst_N74131
            for {
                if (!jfirst_N74131) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N74131 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_id = jm_getGroupId_0(jr_aget(l_groupInterfaceArray, l_index))
            if (jexc != 0) {
    break
    }
            l_groupList = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_id)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_groupList == 0)) {
                jm_putF_3__hSOS(GroupLayerManagerListener__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ddf980741e15, "id: ")), l_id)), this, jr_literal(&jls_a64880e6a417, "onCreateLayerManagerEvent"))
                if (jexc != 0) {
    break
    }
            }
            if jt(jnot(jm_contains_1__hO__xAllBinaryLayer(l_groupList, l_layerInterface))) {
                jm_add_1__hO__xAllBinaryLayer(l_groupList, l_layerInterface)
                if (jexc != 0) {
    break
    }
            } else {
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GroupLayerManagerListener__m_onDeleteLayerManagerEvent_1__pO(this int64, p_layerManagerEvent int64) int64 {
    var l_layerManagerEvent int64 = p_layerManagerEvent
    _ = l_layerManagerEvent
        var l_layerInterface int64 = jm_getLayerInterface_0(l_layerManagerEvent)
        _ = l_layerInterface
        if (jexc != 0) {
    return 0
    }
        var l_groupInterfaceArray int64 = jm_getGroupInterface_0(l_layerInterface)
        _ = l_groupInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_groupInterfaceArray)
        _ = l_size
        var l_id int64 = 0
        _ = l_id
        var l_groupList int64 = 0
        _ = l_groupList
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N74796 bool = true
_ = jfirst_N74796
            for {
                if (!jfirst_N74796) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N74796 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_id = jm_getGroupId_0(jr_aget(l_groupInterfaceArray, l_index))
            if (jexc != 0) {
    break
    }
            l_groupList = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_id)
            if (jexc != 0) {
    break
    }
            jm_remove_1__hO__xAllBinaryLayer(l_groupList, l_layerInterface)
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
func GroupLayerManagerListener__m_log_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_GROUP int64 = jr_literal(&jls_5f4e3691ab1b, "Group: ")
        _ = l_GROUP
        var l_SPACE int64 = jgetf_SPACE(CommonSeps__s_getInstance_0())
        _ = l_SPACE
        if (jexc != 0) {
    return 0
    }
        var l_TOTAL_LABEL int64 = jgetf_TOTAL_LABEL(CommonLabels__s_getInstance_0())
        _ = l_TOTAL_LABEL
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(GroupLayerManagerListener__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N75334 bool = true
_ = jfirst_N75334
            for {
                if (!jfirst_N75334) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N75334 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_groupList int64 = jr_aget(jgetf_objectArray(GroupLayerManagerListener__uget_list(this)), l_index)
            _ = l_groupList
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_GROUP)
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SPACE)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_TOTAL_LABEL)
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_groupList))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SPACE)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GroupLayerManagerListener__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_8bc6a02b08ab, "log"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_d6e048531c93 int64 = 0
var jls_8bc4683bdce0 int64 = 0
var jls_ddf980741e15 int64 = 0
var jls_a64880e6a417 int64 = 0
var jls_5f4e3691ab1b int64 = 0
var jls_8bc6a02b08ab int64 = 0

