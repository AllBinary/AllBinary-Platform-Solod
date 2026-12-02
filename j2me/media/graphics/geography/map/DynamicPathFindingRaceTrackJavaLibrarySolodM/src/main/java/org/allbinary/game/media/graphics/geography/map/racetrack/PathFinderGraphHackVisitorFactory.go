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
// jpackage org.allbinary.game.media.graphics.geography.map.racetrack
// jclass PathFinderGraphHackVisitorFactory extends PathFinderGraphVisitorFactoryBase
// jfield PathFinderGraphHackVisitorFactory edgeMinimum minPathWeight maxPathWeight
var PathFinderGraphHackVisitorFactory__sinit int64 = 0
func PathFinderGraphHackVisitorFactory__clinit() int64 {
	if (PathFinderGraphHackVisitorFactory__sinit != 0) {
		return 0
	}
	PathFinderGraphHackVisitorFactory__sinit = 1
	PathFinderGraphVisitorFactoryBase__clinit()
	return 0
	return 0
}
func PathFinderGraphHackVisitorFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PathFinderGraphHackVisitorFactory__init_3(this int64, p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
	var l_edgeMinimum int64 = p_edgeMinimum
	_ = l_edgeMinimum
	var l_minPathWeight int64 = p_minPathWeight
	_ = l_minPathWeight
	var l_maxPathWeight int64 = p_maxPathWeight
	_ = l_maxPathWeight
	PathFinderGraphVisitorFactoryBase__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PathFinderGraphHackVisitorFactory__initFields(this)
	PathFinderGraphHackVisitorFactory__uset_edgeMinimum(this, l_edgeMinimum)
	PathFinderGraphHackVisitorFactory__uset_minPathWeight(this, l_minPathWeight)
	PathFinderGraphHackVisitorFactory__uset_maxPathWeight(this, l_maxPathWeight)
	return 0
	return 0
}
func PathFinderGraphHackVisitorFactory__new_3(p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
	PathFinderGraphHackVisitorFactory__clinit()
	var this int64 = jnew(jcid_PathFinderGraphHackVisitorFactory, jsize_PathFinderGraphHackVisitorFactory)
	_ = this
	PathFinderGraphHackVisitorFactory__init_3(this, p_edgeMinimum, p_minPathWeight, p_maxPathWeight)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PathFinderGraphHackVisitorFactory__m_getInstance_1__pO(this int64, p_geographicMapInterface int64) int64 {
	var l_geographicMapInterface int64 = p_geographicMapInterface
	_ = l_geographicMapInterface
	return PathFinderGraphHackVisitor__new_4(l_geographicMapInterface, PathFinderGraphHackVisitorFactory__uget_edgeMinimum(this), PathFinderGraphHackVisitorFactory__uget_minPathWeight(this), PathFinderGraphHackVisitorFactory__uget_maxPathWeight(this))
	return 0
	return 0
}

