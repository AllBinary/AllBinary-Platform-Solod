//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *   
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.media.graphics.geography.pathfinding
// jclass StaticPathGenerator extends Object implements PathGeneratorInterface
// jfield StaticPathGenerator logUtil basicArrayListUtil
var StaticPathGenerator__sinit int64 = 0
func StaticPathGenerator__clinit() int64 {
	if (StaticPathGenerator__sinit != 0) {
		return 0
	}
	StaticPathGenerator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StaticPathGenerator__initFields(this int64) int64 {
	StaticPathGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StaticPathGenerator__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPathGenerator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StaticPathGenerator__initFields(this)
	PreLogUtil__s_put_3__hSOS(jr_literal(&jls_48cd79a423fa, "Using Static Path Finding"), this, jgetf_CONSTRUCTOR(CommonStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPathGenerator__new_0() int64 {
	StaticPathGenerator__clinit()
	var this int64 = jnew(jcid_StaticPathGenerator, jsize_StaticPathGenerator)
	_ = this
	StaticPathGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StaticPathGenerator__m_init_2__pOI(this int64, p_geographicMapInterface int64, p_totalPaths int64) int64 {
	var l_geographicMapInterface int64 = p_geographicMapInterface
	_ = l_geographicMapInterface
	var l_totalPaths int64 = p_totalPaths
	_ = l_totalPaths
	return 0
	return 0
}
func StaticPathGenerator__m_getGeographicMapCellPositionListFromBasicGeographicMapCellPositionList_2__pOO(this int64, p_geographicMapCellPositionFactory int64, p_pathList int64) int64 {
	var l_geographicMapCellPositionFactory int64 = p_geographicMapCellPositionFactory
	_ = l_geographicMapCellPositionFactory
	var l_pathList int64 = p_pathList
	_ = l_pathList
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_pathList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_basicGeographicMapCellPosition int64 = 0
	_ = l_basicGeographicMapCellPosition
	var l_geographicMapCellPosition int64 = 0
	_ = l_geographicMapCellPosition
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71604 bool = true
		_ = jfirst_N71604
		for {
			if (!jfirst_N71604) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71604 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_basicGeographicMapCellPosition = jm_get_1__hI(l_pathList, l_index)
			if (jexc != 0) {
				break
			}
			l_geographicMapCellPosition = jm_getAt_2__hII(l_geographicMapCellPositionFactory, jm_getColumn_0(l_basicGeographicMapCellPosition), jm_getRow_0(l_basicGeographicMapCellPosition))
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_list, l_geographicMapCellPosition)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_list
	return 0
	return 0
}
func StaticPathGenerator__m_createList_4__pOOOI(this int64, p_geographicMapInterface int64, p_geographicMapCellHistory int64, p_pathFindingInfo int64, p_totalPaths int64) int64 {
	var l_geographicMapInterface int64 = p_geographicMapInterface
	_ = l_geographicMapInterface
	var l_geographicMapCellHistory int64 = p_geographicMapCellHistory
	_ = l_geographicMapCellHistory
	var l_pathFindingInfo int64 = p_pathFindingInfo
	_ = l_pathFindingInfo
	var l_totalPaths int64 = p_totalPaths
	_ = l_totalPaths
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_pathCacheFactory int64 = PathCacheFactory__s_getInstance_0()
		_ = l_pathCacheFactory
		if (jexc != 0) {
			break
		}
		var l_mapIdInteger int64 = jm_getDataId_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface))
		_ = l_mapIdInteger
		if (jexc != 0) {
			break
		}
		var l_list int64 = jm_getOrCreate_1__hO(l_pathCacheFactory, l_mapIdInteger)
		_ = l_list
		if (jexc != 0) {
			break
		}
		if jt(jb((l_list == jm_getImmutableInstance_0(StaticPathGenerator__uget_basicArrayListUtil(this))))) {
			l_list = BasicArrayListD__new_0()
			if (jexc != 0) {
				break
			}
			var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
			_ = l_smallIntegerSingletonFactory
			if (jexc != 0) {
				break
			}
			var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface)
			_ = l_geographicMapCellPositionFactory
			if (jexc != 0) {
				break
			}
			var l_id int64 = ji((jgetf_OFFSET(PathData__s_getInstance_0()) + jm_intValue_0(l_mapIdInteger)))
			_ = l_id
			if (jexc != 0) {
				break
			}
			var l_basicList int64 = jm_getOrCreate_1__hU(l_pathCacheFactory, jm_getAt_1__hI(l_smallIntegerSingletonFactory, l_id))
			_ = l_basicList
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_basicList)
			_ = l_size
			if (jexc != 0) {
				break
			}
			var l_pathList int64 = 0
			_ = l_pathList
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N72558 bool = true
				_ = jfirst_N72558
				for {
					if (!jfirst_N72558) {
						l_index = ji((l_index + 1))
					}
					jfirst_N72558 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					l_pathList = jm_getGeographicMapCellPositionListFromBasicGeographicMapCellPositionList_2__hOO(this, l_geographicMapCellPositionFactory, jm_get_1__hI(l_basicList, l_index))
					if (jexc != 0) {
						break
					}
					jm_add_1__hO(l_list, l_pathList)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
			jm_add_2__hOO(l_pathCacheFactory, l_mapIdInteger, l_list)
			if (jexc != 0) {
				break
			}
			jm_remove_1__hU(l_pathCacheFactory, jm_getAt_1__hI(l_smallIntegerSingletonFactory, l_id))
			if (jexc != 0) {
				break
			}
		}
		jm_putF_3__hSOS(StaticPathGenerator__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_d86ac58fd8c6, "Using Cached Path(s): ")), jm_toString_1__hO(StringUtil__s_getInstance_0(), l_list))), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			break
		}
		return l_list
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(StaticPathGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
		return BasicArrayListD__new_0()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_48cd79a423fa int64 = 0
var jls_d86ac58fd8c6 int64 = 0

