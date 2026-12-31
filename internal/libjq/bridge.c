#include "bridge.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

jv jq_realpath(jv path);
int jq_testsuite(jv lib_dirs, int verbose, int argc, char **argv);

typedef struct {
  char *data;
  size_t len;
  size_t cap;
} tq_buf;

struct tq_engine {
  jq_state *jq;
  tq_buf compile_err;
  tq_buf debug_err;
  char **inputs;
  int ninputs;
  int input_i;
  tq_input *bound_input;
  char *last_error;
  char *last_error_pos;
};

struct tq_parser {
  jv_parser *parser;
};

struct tq_input {
  jq_util_input_state *state;
};

static void buf_init(tq_buf *b) {
  b->data = NULL;
  b->len = 0;
  b->cap = 0;
}

static void buf_free(tq_buf *b) {
  free(b->data);
  buf_init(b);
}

static int buf_append(tq_buf *b, const char *s, size_t n) {
  if (b->len + n + 1 > b->cap) {
    size_t cap = b->cap ? b->cap : 64;
    while (cap < b->len + n + 1) {
      cap *= 2;
    }
    char *p = realloc(b->data, cap);
    if (!p) {
      return 0;
    }
    b->data = p;
    b->cap = cap;
  }
  memcpy(b->data + b->len, s, n);
  b->len += n;
  b->data[b->len] = 0;
  return 1;
}

static char *jv_to_cstr(jv s) {
  if (!jv_is_valid(s) || jv_get_kind(s) != JV_KIND_STRING) {
    jv_free(s);
    return NULL;
  }
  const char *v = jv_string_value(s);
  char *out = strdup(v ? v : "");
  jv_free(s);
  return out;
}

static char *dump_value(jv v, int dumpopts) {
  jv dumped = jv_dump_string(v, dumpopts);
  return jv_to_cstr(dumped);
}

static void error_cb(void *data, jv msg) {
  tq_engine *e = data;
  jv formatted = jq_format_error(jv_copy(msg));
  if (jv_is_valid(formatted) && jv_get_kind(formatted) == JV_KIND_STRING) {
    buf_append(&e->compile_err, jv_string_value(formatted),
               (size_t)jv_string_length_bytes(jv_copy(formatted)));
  }
  jv_free(formatted);
  jv_free(msg);
}

static void debug_cb(void *data, jv input) {
  tq_engine *e = data;
  jv arr = JV_ARRAY(jv_string("DEBUG:"), input);
  jv dumped = jv_dump_string(arr, 0);
  if (jv_is_valid(dumped) && jv_get_kind(dumped) == JV_KIND_STRING) {
    buf_append(&e->debug_err, jv_string_value(dumped),
               (size_t)jv_string_length_bytes(jv_copy(dumped)));
    buf_append(&e->debug_err, "\n", 1);
  }
  jv_free(dumped);
}

static void stderr_cb(void *data, jv input) {
  tq_engine *e = data;
  if (jv_get_kind(input) == JV_KIND_STRING) {
    buf_append(&e->debug_err, jv_string_value(input),
               (size_t)jv_string_length_bytes(jv_copy(input)));
    jv_free(input);
    return;
  }
  jv dumped = jv_dump_string(input, 0);
  if (jv_is_valid(dumped) && jv_get_kind(dumped) == JV_KIND_STRING) {
    buf_append(&e->debug_err, jv_string_value(dumped),
               (size_t)jv_string_length_bytes(jv_copy(dumped)));
  }
  jv_free(dumped);
}

static jv input_cb(jq_state *jq, void *data) {
  tq_engine *e = data;
  (void)jq;
  if (e->bound_input) {
    return jq_util_input_next_input_cb(jq, e->bound_input->state);
  }
  if (e->input_i >= e->ninputs) {
    return jv_invalid();
  }
  const char *txt = e->inputs[e->input_i++];
  jv v = jv_parse(txt);
  return v;
}

tq_engine *tq_engine_new(void) {
  tq_engine *e = calloc(1, sizeof(*e));
  if (!e) {
    return NULL;
  }
  e->jq = jq_init();
  if (!e->jq) {
    free(e);
    return NULL;
  }
  buf_init(&e->compile_err);
  buf_init(&e->debug_err);
  jq_set_error_cb(e->jq, error_cb, e);
  jq_set_debug_cb(e->jq, debug_cb, e);
  jq_set_stderr_cb(e->jq, stderr_cb, e);
  jq_set_input_cb(e->jq, input_cb, e);
  return e;
}

void tq_engine_free(tq_engine *e) {
  if (!e) {
    return;
  }
  tq_engine_clear_input(e);
  free(e->last_error);
  free(e->last_error_pos);
  buf_free(&e->compile_err);
  buf_free(&e->debug_err);
  if (e->jq) {
    jq_teardown(&e->jq);
  }
  free(e);
}

void tq_engine_set_origin(tq_engine *e, const char *origin) {
  jq_set_attr(e->jq, jv_string("JQ_ORIGIN"), jv_string(origin ? origin : "."));
  jq_set_attr(e->jq, jv_string("VERSION_DIR"), jv_string("1.8.1"));
}

void tq_engine_set_program_origin(tq_engine *e, const char *origin) {
  jq_set_attr(e->jq, jv_string("PROGRAM_ORIGIN"), jq_realpath(jv_string(origin ? origin : ".")));
}

void tq_engine_set_library_paths(tq_engine *e, const char **paths, int n) {
  jv arr = jv_array();
  for (int i = 0; i < n; i++) {
    arr = jv_array_append(arr, jq_realpath(jv_string(paths[i])));
  }
  jq_set_attr(e->jq, jv_string("JQ_LIBRARY_PATH"), arr);
}

int tq_engine_set_colors(const char *colors) {
  return jq_set_colors(colors);
}

char *tq_engine_compile(tq_engine *e, const char *program, const char *args_json) {
  buf_free(&e->compile_err);
  buf_init(&e->compile_err);
  jv args = jv_parse(args_json ? args_json : "{}");
  if (!jv_is_valid(args)) {
    jv_free(args);
    return strdup("tq: invalid program arguments");
  }
  int ok = jq_compile_args(e->jq, program, args);
  if (!ok) {
    if (e->compile_err.data) {
      return strdup(e->compile_err.data);
    }
    return strdup("tq: compile error");
  }
  return NULL;
}

void tq_engine_clear_input(tq_engine *e) {
  if (!e) {
    return;
  }
  for (int i = 0; i < e->ninputs; i++) {
    free(e->inputs[i]);
  }
  free(e->inputs);
  e->inputs = NULL;
  e->ninputs = 0;
  e->input_i = 0;
}

void tq_engine_set_input_json(tq_engine *e, const char **values, int n) {
  tq_engine_clear_input(e);
  e->bound_input = NULL;
  if (n <= 0) {
    return;
  }
  e->inputs = calloc((size_t)n, sizeof(char *));
  if (!e->inputs) {
    return;
  }
  e->ninputs = n;
  for (int i = 0; i < n; i++) {
    e->inputs[i] = strdup(values[i] ? values[i] : "null");
  }
}

void tq_engine_bind_input(tq_engine *e, tq_input *in) {
  e->bound_input = in;
  if (in) {
    jq_set_input_cb(e->jq, jq_util_input_next_input_cb, in->state);
  } else {
    jq_set_input_cb(e->jq, input_cb, e);
  }
}

int tq_engine_start(tq_engine *e, const char *input_json, int flags) {
  free(e->last_error);
  free(e->last_error_pos);
  e->last_error = NULL;
  e->last_error_pos = NULL;
  jv v = jv_parse(input_json ? input_json : "null");
  if (!jv_is_valid(v)) {
    jv msg = jv_invalid_get_msg(v);
    e->last_error = jv_to_cstr(msg);
    return 0;
  }
  jq_start(e->jq, v, flags);
  return 1;
}

int tq_engine_next(tq_engine *e, char **out, int *out_len, int *kind, int dumpopts, int raw, int ascii, int raw0) {
  *out = NULL;
  *out_len = 0;
  *kind = 0;
  jv result = jq_next(e->jq);
  if (jv_is_valid(result)) {
    if (raw && jv_get_kind(result) == JV_KIND_STRING) {
      const char *s = jv_string_value(result);
      int nbytes = jv_string_length_bytes(jv_copy(result));
      if (raw0 && (int)strlen(s) != nbytes) {
        jv_free(result);
        e->last_error = strdup("Cannot dump a string containing NUL with --raw-output0 option");
        e->last_error_pos = strdup("<unknown>");
        return -1;
      }
      if (ascii) {
        *out = dump_value(result, JV_PRINT_ASCII);
        *out_len = *out ? (int)strlen(*out) : 0;
        *kind = 0;
      } else {
        char *buf = malloc((size_t)nbytes + 1);
        if (!buf) {
          jv_free(result);
          return -1;
        }
        memcpy(buf, s, (size_t)nbytes);
        buf[nbytes] = 0;
        *out = buf;
        *out_len = nbytes;
        *kind = 1;
      }
      jv_free(result);
      return 1;
    }
    *out = dump_value(result, dumpopts);
    *out_len = *out ? (int)strlen(*out) : 0;
    *kind = 0;
    return 1;
  }
  if (jq_halted(e->jq)) {
    jv_free(result);
    return 0;
  }
  if (jv_invalid_has_msg(jv_copy(result))) {
    jv msg = jv_invalid_get_msg(jv_copy(result));
    if (jv_get_kind(msg) == JV_KIND_STRING) {
      e->last_error = jv_to_cstr(msg);
    } else {
      jv dumped = jv_dump_string(msg, 0);
      char *body = jv_to_cstr(dumped);
      if (body) {
        size_t n = strlen(body) + 32;
        e->last_error = malloc(n);
        if (e->last_error) {
          snprintf(e->last_error, n, "(not a string): %s", body);
        }
        free(body);
      }
    }
    if (e->bound_input) {
      jv pos = jq_util_input_get_position(e->jq);
      e->last_error_pos = jv_to_cstr(pos);
    } else {
      e->last_error_pos = strdup("<unknown>");
    }
    jv_free(result);
    return -1;
  }
  jv_free(result);
  return 0;
}

int tq_engine_halted(tq_engine *e) {
  return jq_halted(e->jq);
}

int tq_engine_halt_exit_code(tq_engine *e) {
  jv exit_code = jq_get_exit_code(e->jq);
  int ret = 0;
  if (!jv_is_valid(exit_code)) {
    ret = 0;
  } else if (jv_get_kind(exit_code) == JV_KIND_NUMBER) {
    ret = (int)jv_number_value(exit_code);
  } else {
    ret = 5;
  }
  jv_free(exit_code);
  return ret;
}

char *tq_engine_halt_message(tq_engine *e) {
  jv error_message = jq_get_error_message(e->jq);
  if (jv_get_kind(error_message) == JV_KIND_STRING) {
    return jv_to_cstr(error_message);
  }
  if (jv_get_kind(error_message) == JV_KIND_NULL) {
    jv_free(error_message);
    return NULL;
  }
  if (jv_is_valid(error_message)) {
    jv dumped = jv_dump_string(error_message, 0);
    return jv_to_cstr(dumped);
  }
  jv_free(error_message);
  return NULL;
}

char *tq_engine_error(tq_engine *e) {
  if (!e->last_error) {
    return NULL;
  }
  return strdup(e->last_error);
}

char *tq_engine_error_position(tq_engine *e) {
  if (!e->last_error_pos) {
    return NULL;
  }
  return strdup(e->last_error_pos);
}

char *tq_engine_take_side_output(tq_engine *e) {
  if (!e->debug_err.data || e->debug_err.len == 0) {
    return NULL;
  }
  char *out = strdup(e->debug_err.data);
  buf_free(&e->debug_err);
  buf_init(&e->debug_err);
  return out;
}

char *tq_parse_json(const char *text, int len) {
  jv v = jv_parse_sized(text, len);
  if (!jv_is_valid(v)) {
    jv msg = jv_invalid_get_msg(v);
    char *m = jv_to_cstr(msg);
    /* encode error as invalid marker by returning NULL; caller uses parser */
    free(m);
    return NULL;
  }
  return dump_value(v, 0);
}

char *tq_dump_json(const char *text, int dumpopts) {
  jv v = jv_parse(text);
  if (!jv_is_valid(v)) {
    jv_free(v);
    return NULL;
  }
  return dump_value(v, dumpopts);
}

tq_parser *tq_parser_create(int flags) {
  tq_parser *p = calloc(1, sizeof(*p));
  if (!p) {
    return NULL;
  }
  p->parser = jv_parser_new(flags);
  if (!p->parser) {
    free(p);
    return NULL;
  }
  return p;
}

void tq_parser_destroy(tq_parser *p) {
  if (!p) {
    return;
  }
  if (p->parser) {
    jv_parser_free(p->parser);
  }
  free(p);
}

void tq_parser_feed(tq_parser *p, const char *buf, int len, int is_last) {
  jv_parser_set_buf(p->parser, buf, len, !is_last);
}

int tq_parser_next(tq_parser *p, char **out_json, char **err) {
  *out_json = NULL;
  *err = NULL;
  jv value = jv_parser_next(p->parser);
  if (jv_is_valid(value)) {
    *out_json = dump_value(value, 0);
    return 1;
  }
  if (jv_invalid_has_msg(jv_copy(value))) {
    jv msg = jv_invalid_get_msg(value);
    *err = jv_to_cstr(msg);
    return -1;
  }
  jv_free(value);
  return 0;
}

tq_input *tq_input_new(void) {
  tq_input *in = calloc(1, sizeof(*in));
  if (!in) {
    return NULL;
  }
  in->state = jq_util_input_init(NULL, NULL);
  if (!in->state) {
    free(in);
    return NULL;
  }
  return in;
}

void tq_input_free(tq_input *in) {
  if (!in) {
    return;
  }
  if (in->state) {
    jq_util_input_free(&in->state);
  }
  free(in);
}

void tq_input_add(tq_input *in, const char *path) {
  jq_util_input_add_input(in->state, path);
}

void tq_input_set_parser(tq_input *in, int parser_flags, int raw, int slurp) {
  if (raw) {
    jq_util_input_set_parser(in->state, NULL, slurp ? 1 : 0);
  } else {
    jq_util_input_set_parser(in->state, jv_parser_new(parser_flags), slurp ? 1 : 0);
  }
}

int tq_input_errors(tq_input *in) {
  return jq_util_input_errors(in->state);
}

int tq_input_next(tq_input *in, char **out_json, char **err) {
  *out_json = NULL;
  *err = NULL;
  jv value = jq_util_input_next_input(in->state);
  if (jv_is_valid(value)) {
    *out_json = dump_value(value, 0);
    return 1;
  }
  if (jv_invalid_has_msg(jv_copy(value))) {
    jv msg = jv_invalid_get_msg(value);
    *err = jv_to_cstr(msg);
    return -1;
  }
  jv_free(value);
  return 0;
}

char *tq_load_file(const char *path, int raw) {
  jv data = jv_load_file(path, raw);
  if (!jv_is_valid(data)) {
    jv msg = jv_invalid_get_msg(data);
    char *m = jv_to_cstr(msg);
    if (!m) {
      return strdup("ERR:could not load file");
    }
    size_t n = strlen(m) + 5;
    char *out = malloc(n);
    if (out) {
      snprintf(out, n, "ERR:%s", m);
    }
    free(m);
    return out;
  }
  if (raw) {
    return jv_to_cstr(data);
  }
  return dump_value(data, 0);
}

char *tq_realpath(const char *path) {
  return jv_to_cstr(jq_realpath(jv_string(path)));
}

int tq_run_tests(const char **lib_paths, int nlib, int verbose, int argc, char **argv) {
  jv dirs = jv_array();
  for (int i = 0; i < nlib; i++) {
    dirs = jv_array_append(dirs, jv_string(lib_paths[i]));
  }
  return jq_testsuite(dirs, verbose, argc, argv);
}
