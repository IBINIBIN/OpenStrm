package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"strmkit/engine"
)

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

// ---- Task CRUD ----

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var task engine.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid JSON: "+err.Error())
		return
	}

	if task.Name == "" {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "name is required")
		return
	}
	if task.SourcePath == "" || task.OutputPath == "" {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "source_path and output_path are required")
		return
	}
	if task.StrmTemplate == "" {
		task.StrmTemplate = "{relative_path}"
	}

	id, err := s.eng.TaskStore().Create(&task)
	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, err.Error())
		return
	}
	writeOK(w, map[string]int64{"id": id})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.eng.TaskStore().List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, err.Error())
		return
	}
	if tasks == nil {
		tasks = []*engine.Task{}
	}
	writeOK(w, tasks)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid id")
		return
	}

	task, err := s.eng.TaskStore().Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "task not found")
		return
	}
	writeOK(w, task)
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid id")
		return
	}

	existing, err := s.eng.TaskStore().Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "task not found")
		return
	}

	// 部分更新：先 decode 到 map，避免零值覆盖
	var updates map[string]any
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid JSON: "+err.Error())
		return
	}

	// 只更新请求中出现的字段
	if v, ok := updates["name"]; ok {
		existing.Name = v.(string)
	}
	if v, ok := updates["source_path"]; ok {
		existing.SourcePath = v.(string)
	}
	if v, ok := updates["output_path"]; ok {
		existing.OutputPath = v.(string)
	}
	if v, ok := updates["strm_template"]; ok {
		existing.StrmTemplate = v.(string)
	}
	if v, ok := updates["template_vars"]; ok {
		tv, _ := json.Marshal(v)
		if err := json.Unmarshal(tv, &existing.TemplateVars); err != nil {
			writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid template_vars: "+err.Error())
			return
		}
	}
	if v, ok := updates["filter_extensions"]; ok {
		fv, _ := json.Marshal(v)
		if err := json.Unmarshal(fv, &existing.FilterExtensions); err != nil {
			writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid filter_extensions: "+err.Error())
			return
		}
	}
	if v, ok := updates["min_size_mb"]; ok {
		existing.MinSizeMB = int64(v.(float64))
	}
	if v, ok := updates["companion_files"]; ok {
		cv, _ := json.Marshal(v)
		if err := json.Unmarshal(cv, &existing.CompanionFiles); err != nil {
			writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid companion_files: "+err.Error())
			return
		}
	}
	if v, ok := updates["incremental"]; ok {
		existing.Incremental = v.(bool)
	}
	if v, ok := updates["sync_delete"]; ok {
		existing.SyncDelete = v.(bool)
	}
	if v, ok := updates["enabled"]; ok {
		existing.Enabled = v.(bool)
	}

	if err := s.eng.TaskStore().Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, err.Error())
		return
	}
	writeOK(w, existing)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid id")
		return
	}

	if err := s.eng.TaskStore().Delete(id); err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, err.Error())
		return
	}
	writeOK(w, nil)
}

// ---- Run + Logs ----

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid id")
		return
	}

	// 检查任务是否启用
	task, err := s.eng.TaskStore().Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "task not found")
		return
	}
	if !task.Enabled {
		writeError(w, http.StatusBadRequest, ErrCodeDisabled, "task is disabled")
		return
	}

	if err := s.eng.Run(id); err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeEngine, err.Error())
		return
	}

	// 查询最近一条日志获取执行结果
	logs, err := s.eng.Logger().GetLogs(id, 1)
	if err != nil || len(logs) == 0 {
		writeOK(w, map[string]any{"new_files": 0, "deleted_files": 0, "error": "log not found"})
		return
	}
	lastLog := logs[0]
	var errorVal any
	if lastLog.ErrorMsg != "" {
		errorVal = lastLog.ErrorMsg
	}
	writeOK(w, map[string]any{
		"new_files":     lastLog.NewFiles,
		"deleted_files": lastLog.DeletedFiles,
		"error":         errorVal,
	})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeValidation, "invalid id")
		return
	}

	logs, err := s.eng.Logger().GetLogs(id, 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrCodeInternal, err.Error())
		return
	}
	if logs == nil {
		logs = []*engine.TaskLog{}
	}
	writeOK(w, logs)
}
