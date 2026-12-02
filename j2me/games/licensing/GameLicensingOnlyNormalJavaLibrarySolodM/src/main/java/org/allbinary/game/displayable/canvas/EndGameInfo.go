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
// jpackage org.allbinary.game.displayable.canvas
// jclass EndGameInfo extends Object
// jfield EndGameInfo NORMAL_GAME_OVER NORMAL_GAME_OVER_WIN gameOverStr winStr
var EndGameInfo__sinit int64 = 0
func EndGameInfo__clinit() int64 {
	if (EndGameInfo__sinit != 0) {
		return 0
	}
	EndGameInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func EndGameInfo__initFields(this int64) int64 {
	EndGameInfo__uset_NORMAL_GAME_OVER(this, jr_literal(&jls_cbf3e235e4a5, "Game Over"))
	if (jexc != 0) {
		return 0
	}
	EndGameInfo__uset_NORMAL_GAME_OVER_WIN(this, jr_literal(&jls_30b7f5d27a18, "You Won"))
	if (jexc != 0) {
		return 0
	}
	EndGameInfo__uset_gameOverStr(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	EndGameInfo__uset_winStr(this, EndGameInfo__uget_gameOverStr(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EndGameInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EndGameInfo__initFields(this)
	return 0
	return 0
}
func EndGameInfo__new_0() int64 {
	EndGameInfo__clinit()
	var this int64 = jnew(jcid_EndGameInfo, jsize_EndGameInfo)
	_ = this
	EndGameInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EndGameInfo__m_update_2__pOO(this int64, p_gameInfo int64, p_myCanvas int64) int64 {
	var l_gameInfo int64 = p_gameInfo
	_ = l_gameInfo
	var l_myCanvas int64 = p_myCanvas
	_ = l_myCanvas
	jm_setGameOverStr_1__hS(this, EndGameInfo__uget_NORMAL_GAME_OVER(this))
	if (jexc != 0) {
		return 0
	}
	jm_setWinStr_1__hS(this, EndGameInfo__uget_NORMAL_GAME_OVER_WIN(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EndGameInfo__m_getGameOverStr_0(this int64) int64 {
	return EndGameInfo__uget_gameOverStr(this)
	return 0
	return 0
}
func EndGameInfo__m_setGameOverStr_1__pS(this int64, p_gameOverStr int64) int64 {
	var l_gameOverStr int64 = p_gameOverStr
	_ = l_gameOverStr
	EndGameInfo__uset_gameOverStr(this, l_gameOverStr)
	return 0
	return 0
}
func EndGameInfo__m_getWinStr_0(this int64) int64 {
	return EndGameInfo__uget_winStr(this)
	return 0
	return 0
}
func EndGameInfo__m_setWinStr_1__pS(this int64, p_winStr int64) int64 {
	var l_winStr int64 = p_winStr
	_ = l_winStr
	EndGameInfo__uset_winStr(this, l_winStr)
	return 0
	return 0
}
var jls_cbf3e235e4a5 int64 = 0
var jls_30b7f5d27a18 int64 = 0

