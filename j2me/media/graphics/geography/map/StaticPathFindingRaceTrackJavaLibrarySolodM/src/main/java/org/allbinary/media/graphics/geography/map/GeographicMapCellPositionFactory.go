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
// jpackage org.allbinary.media.graphics.geography.map
// jclass GeographicMapCellPositionFactory extends GeographicMapCellPositionBaseFactory
// jfield GeographicMapCellPositionFactory logUtil
var GeographicMapCellPositionFactory__sinit int64 = 0
var GeographicMapCellPositionFactory__sv_hashtable int64 = 0
func GeographicMapCellPositionFactory__sget_hashtable() int64 {
	GeographicMapCellPositionFactory__clinit()
	return GeographicMapCellPositionFactory__sv_hashtable
	return 0
}
func GeographicMapCellPositionFactory__sset_hashtable(v int64) int64 {
	GeographicMapCellPositionFactory__clinit()
	GeographicMapCellPositionFactory__sv_hashtable = v
	return v
	return 0
}
func GeographicMapCellPositionFactory__clinit() int64 {
	if (GeographicMapCellPositionFactory__sinit != 0) {
		return 0
	}
	GeographicMapCellPositionFactory__sinit = 1
	GeographicMapCellPositionBaseFactory__clinit()
	GeographicMapCellPositionFactory__sv_hashtable = jm_createHashtable_0(StdUtil__s_getInstance_0())
	return 0
	return 0
}
func GeographicMapCellPositionFactory__initFields(this int64) int64 {
	GeographicMapCellPositionFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GeographicMapCellPositionFactory__init_0(this int64) int64 {
	GeographicMapCellPositionBaseFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return GeographicMapCellPositionFactory__initFields(this)
	return 0
}
func GeographicMapCellPositionFactory__new_0() int64 {
	GeographicMapCellPositionFactory__clinit()
	var this int64 = jnew(jcid_GeographicMapCellPositionFactory, jsize_GeographicMapCellPositionFactory)
	_ = this
	GeographicMapCellPositionFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GeographicMapCellPositionFactory__m_getInstance_1__pO(this int64, p_geographicMapInterface int64) int64 {
	var l_geographicMapInterface int64 = p_geographicMapInterface
	_ = l_geographicMapInterface
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
	_ = l_allBinaryTiledLayer
	if (jexc != 0) {
		return 0
	}
	var l_geographicMapCellPositionFactoryCanBeNull int64 = jm_get_1__hU(GeographicMapCellPositionFactory__sget_hashtable(), jm_getDataId_0(l_allBinaryTiledLayer))
	_ = l_geographicMapCellPositionFactoryCanBeNull
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_geographicMapCellPositionFactoryCanBeNull == 0))) {
		jm_putF_3__hSOS(GeographicMapCellPositionFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_a93e79afbdb2, "Creating GeographicMapCellPositionFactory for TileLayer: ")), jm_intValue_0(jm_getDataId_0(l_allBinaryTiledLayer)))), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		l_geographicMapCellPositionFactoryCanBeNull = BasicGeographicMapCellPositionFactory__new_1(l_geographicMapInterface)
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hUO(GeographicMapCellPositionFactory__sget_hashtable(), jm_getDataId_0(l_allBinaryTiledLayer), l_geographicMapCellPositionFactoryCanBeNull)
		if (jexc != 0) {
			return 0
		}
		return l_geographicMapCellPositionFactoryCanBeNull
	} else {
		jm_putF_3__hSOS(GeographicMapCellPositionFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_c4acd985b025, "Reusing GeographicMapCellPositionFactory for TileLayer: ")), jm_intValue_0(jm_getDataId_0(l_allBinaryTiledLayer)))), this, jgetf_GET_INSTANCE(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		return l_geographicMapCellPositionFactoryCanBeNull
	}
	return 0
	return 0
}
func GeographicMapCellPositionFactory__s_getHashtable_0() int64 {
	GeographicMapCellPositionFactory__clinit()
	return GeographicMapCellPositionFactory__sget_hashtable()
	return 0
	return 0
}
var jls_a93e79afbdb2 int64 = 0
var jls_c4acd985b025 int64 = 0

