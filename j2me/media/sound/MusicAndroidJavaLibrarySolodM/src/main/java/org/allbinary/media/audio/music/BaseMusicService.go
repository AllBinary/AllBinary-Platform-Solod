// Generated Code Do Not Modify
// jpackage org.allbinary.media.audio.music
// jclass BaseMusicService extends Service
// jfield BaseMusicService logUtil commonStrings commonStateStrings ALREADY_PLAYING WAITING_FOR_MUSIC_TO_END player songId leftVolume rightVolume
var BaseMusicService__sinit int64 = 0
func BaseMusicService__clinit() int64 {
	if (BaseMusicService__sinit != 0) {
		return 0
	}
	BaseMusicService__sinit = 1
	Service__clinit()
	return 0
	return 0
}
func BaseMusicService__initFields(this int64) int64 {
	BaseMusicService__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_commonStateStrings(this, CommonStateStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_ALREADY_PLAYING(this, jr_literal(&jls_24303d7f67c8, "This is one song per music service"))
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_WAITING_FOR_MUSIC_TO_END(this, jr_literal(&jls_b5b241766a37, "Waiting for music to end"))
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_player(this, NullAndroidCanvas__sget_NULL_MEDIA_PLAYER())
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_songId(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_leftVolume(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__uset_rightVolume(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BaseMusicService__init_0(this int64) int64 {
	Service__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return BaseMusicService__initFields(this)
	return 0
}
func BaseMusicService__new_0() int64 {
	BaseMusicService__clinit()
	var this int64 = jnew(jcid_BaseMusicService, jsize_BaseMusicService)
	_ = this
	BaseMusicService__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BaseMusicService__m_onBind_1__pO(this int64, p_intent int64) int64 {
	var l_intent int64 = p_intent
	_ = l_intent
	jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_BIND(BaseMusicService__uget_commonStateStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func BaseMusicService__m_onCreate_0(this int64) int64 {
	jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_CREATE(BaseMusicService__uget_commonStateStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BaseMusicService__m_onDestroy_0(this int64) int64 {
	jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_DESTROY(BaseMusicService__uget_commonStateStrings(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((BaseMusicService__uget_player(this) != NullAndroidCanvas__sget_NULL_MEDIA_PLAYER()))) {
		jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_PAUSE(BaseMusicService__uget_commonStateStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_stop_0(BaseMusicService__uget_player(this))
		if (jexc != 0) {
			return 0
		}
		jm_reset_0(BaseMusicService__uget_player(this))
		if (jexc != 0) {
			return 0
		}
		jm_release_0(BaseMusicService__uget_player(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func BaseMusicService__m_pause_0(this int64) int64 {
	if jt(jb((BaseMusicService__uget_player(this) != NullAndroidCanvas__sget_NULL_MEDIA_PLAYER()))) {
		jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_PAUSE(BaseMusicService__uget_commonStateStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_pause_0(BaseMusicService__uget_player(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func BaseMusicService__m_resume_0(this int64) int64 {
	if jt(jb((jt(jb((BaseMusicService__uget_player(this) != NullAndroidCanvas__sget_NULL_MEDIA_PLAYER()))) && jt(jnot(jm_isPlaying_0(BaseMusicService__uget_player(this))))))) {
		jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_RESUME(BaseMusicService__uget_commonStateStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_start_0(BaseMusicService__uget_player(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func BaseMusicService__m_start_0(this int64) int64 {
	BaseMusicService__uset_player(this, MediaPlayer__s_create_2__hOI(this, BaseMusicService__uget_songId(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setVolume_2__hDD(BaseMusicService__uget_player(this), jd2f(jd((jf((jd2f(jl2d(BaseMusicService__uget_leftVolume(this))))) / jf(jd(100.0))))), jd2f(jd((jf((jd2f(jl2d(BaseMusicService__uget_rightVolume(this))))) / jf(jd(100.0))))))
	if (jexc != 0) {
		return 0
	}
	jm_setLooping_1__hZ(BaseMusicService__uget_player(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_start_0(BaseMusicService__uget_player(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BaseMusicService__m_onStart_2__pOI(this int64, p_intent int64, p_startid int64) int64 {
	var l_intent int64 = p_intent
	_ = l_intent
	var l_startid int64 = p_startid
	_ = l_startid
	jm_onStartCommandIntent_1__hO(this, l_intent)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_START(BaseMusicService__uget_commonStateStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BaseMusicService__m_onStartCommand_3__pOII(this int64, p_intent int64, p_flags int64, p_startId int64) int64 {
	var l_intent int64 = p_intent
	_ = l_intent
	var l_flags int64 = p_flags
	_ = l_flags
	var l_startId int64 = p_startId
	_ = l_startId
	jm_onStartCommandIntent_1__hO(this, l_intent)
	if (jexc != 0) {
		return 0
	}
	return Service__sget_START_STICKY()
	return 0
	return 0
}
func BaseMusicService__m_onStartCommandIntent_1__pO(this int64, p_intent int64) int64 {
	var l_intent int64 = p_intent
	_ = l_intent
	jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jgetf_START(BaseMusicService__uget_commonStrings(this)), this, jgetf_ON_START_COMMAND(BaseMusicService__uget_commonStateStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_musicStrings int64 = MusicStrings__s_getInstance_0()
	_ = l_musicStrings
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_intent != 0))) {
		var l_command int64 = jm_getIntExtra_2__hSI(l_intent, jgetf_ON_START_COMMAND(BaseMusicService__uget_commonStateStrings(this)), ((-1)))
		_ = l_command
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), jr_concat(jgetf_COMMAND_LABEL(CommonLabels__s_getInstance_0()), jr_strOfLong(l_command)), this, jgetf_ON_START_COMMAND(BaseMusicService__uget_commonStateStrings(this)))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_command == 1))) {
			jm_pause_0(this)
			if (jexc != 0) {
				return 0
			}
			return 0
		} else if jt(jb((l_command == 2))) {
			jm_resume_0(this)
			if (jexc != 0) {
				return 0
			}
			return 0
		} else {
			BaseMusicService__uset_songId(this, jm_getIntExtra_2__hSI(l_intent, jgetf_SONG_EXTRA(l_musicStrings), ((-1))))
			if (jexc != 0) {
				return 0
			}
			BaseMusicService__uset_leftVolume(this, jm_getIntExtra_2__hSI(l_intent, jgetf_LEFT_VOLUME(l_musicStrings), ((-1))))
			if (jexc != 0) {
				return 0
			}
			BaseMusicService__uset_rightVolume(this, jm_getIntExtra_2__hSI(l_intent, jgetf_RIGHT_VOLUME(l_musicStrings), ((-1))))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(RuntimeException__new_1(jr_literal(&jls_8a1f2097edc3, "Started service without intent")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((BaseMusicService__uget_songId(this) != ((-1))))) {
		System__s_gc_0()
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jb((BaseMusicService__uget_player(this) != NullAndroidCanvas__sget_NULL_MEDIA_PLAYER()))) && jt(jm_isPlaying_0(BaseMusicService__uget_player(this)))))) {
			var l_player int64 = BaseMusicService__uget_player(this)
			_ = l_player
			jm_putF_3__hSOS(BaseMusicService__uget_logUtil(this), BaseMusicService__uget_ALREADY_PLAYING(this), this, jgetf_ON_START_COMMAND(BaseMusicService__uget_commonStateStrings(this)))
			if (jexc != 0) {
				return 0
			}
			var l_runnable int64 = MusicRunnable__new_3(this, l_player, l_intent)
			_ = l_runnable
			if (jexc != 0) {
				return 0
			}
			var l_thread int64 = Thread__new_1(l_runnable)
			_ = l_thread
			if (jexc != 0) {
				return 0
			}
			jm_start_0(l_thread)
			if (jexc != 0) {
				return 0
			}
			return 0
		}
		jm_start_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
// jclass MusicRunnable extends Service
// jfield MusicRunnable baseMusicService player intent
// jouter MusicRunnable BaseMusicService
var MusicRunnable__sinit int64 = 0
func MusicRunnable__clinit() int64 {
	if (MusicRunnable__sinit != 0) {
		return 0
	}
	MusicRunnable__sinit = 1
	Service__clinit()
	return 0
	return 0
}
func MusicRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func BaseMusicService__init_3(this int64, p_baseMusicService int64, p_player int64, p_intent int64) int64 {
	var l_baseMusicService int64 = p_baseMusicService
	_ = l_baseMusicService
	var l_player int64 = p_player
	_ = l_player
	var l_intent int64 = p_intent
	_ = l_intent
	Service__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BaseMusicService__initFields(this)
	BaseMusicService__uset_baseMusicService(this, l_baseMusicService)
	BaseMusicService__uset_player(this, l_player)
	BaseMusicService__uset_intent(this, l_intent)
	return 0
	return 0
}
func BaseMusicService__new_3(p_baseMusicService int64, p_player int64, p_intent int64) int64 {
	BaseMusicService__clinit()
	var this int64 = jnew(jcid_BaseMusicService, jsize_BaseMusicService)
	_ = this
	BaseMusicService__init_3(this, p_baseMusicService, p_player, p_intent)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BaseMusicService__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_commonStateStrings int64 = CommonStateStrings__s_getInstance_0()
	_ = l_commonStateStrings
	if (jexc != 0) {
		return 0
	}
	for {
		for jt(jm_isPlaying_0(BaseMusicService__uget_player(this))) {
			jm_putF_3__hSOS(l_logUtil, jgetf_WAITING_FOR_MUSIC_TO_END(BaseMusicService__uget_baseMusicService(this)), this, jgetf_ON_START_COMMAND(l_commonStateStrings))
			if (jexc != 0) {
				break
			}
			Thread__s_sleep_1__hI(1200)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_onStartCommandIntent_1__hO(BaseMusicService__uget_baseMusicService(this), BaseMusicService__uget_intent(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_ON_START_COMMAND(l_commonStateStrings), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_24303d7f67c8 int64 = 0
var jls_b5b241766a37 int64 = 0
var jls_8a1f2097edc3 int64 = 0

