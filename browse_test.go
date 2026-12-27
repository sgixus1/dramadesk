package main

import "testing"

func TestMergeCatalog(t *testing.T) {
	home := catalog([]byte(`_ROUTER_DATA = {"series_id":"321","series_title":"剧","episode_cnt":99}`))
	cats := catalog([]byte(`_ROUTER_DATA = [{"series_id":"321","series_name":"剧","episode_cnt":99,"accessible_episode_cnt":3,"series_intro":"故事","tags":["爱情"],"celebrities":[{"nickname":"李","sub_title":"饰 A"}]},{"series_id":"a/b","series_name":"bad","episode_cnt":5}]`))
	rank := catalog([]byte(`_ROUTER_DATA = {"seriesId":"321","rankType":"hot_play","rank":2}`))
	all := mergePages([][]Show{home, cats, nil, nil, rank})
	if len(all) != 1 {
		t.Fatal(all)
	}
	s := all[0]
	if s.Count != 99 || s.Access == nil || *s.Access != 3 || s.Intro != "故事" || s.Tags != "爱情" || len(s.Cast) != 1 || s.Cast[0] != "李 饰 A" || s.Kind != "Live action" || !s.Featured || s.Rank != 2 {
		t.Fatal(s)
	}
	if len(mergePages([][]Show{nil, cats, nil, nil, nil})) != 1 {
		t.Fatal("partial response dropped")
	}
}
