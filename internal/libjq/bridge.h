#ifndef TQ_BRIDGE_H
#define TQ_BRIDGE_H

#include <jv.h>
#include <jq.h>

typedef struct tq_engine tq_engine;

tq_engine *tq_engine_new(void);
void tq_engine_free(tq_engine *e);

void tq_engine_set_origin(tq_engine *e, const char *origin);
void tq_engine_set_program_origin(tq_engine *e, const char *origin);
void tq_engine_set_library_paths(tq_engine *e, const char **paths, int n);
int tq_engine_set_colors(const char *colors);

char *tq_engine_compile(tq_engine *e, const char *program, const char *args_json);

void tq_engine_set_input_json(tq_engine *e, const char **values, int n);
void tq_engine_clear_input(tq_engine *e);

int tq_engine_start(tq_engine *e, const char *input_json, int flags);
/* returns 1 if a value was produced, 0 if done, -1 on error.
   kind: 0 = dumped JSON/text in out, 1 = raw string bytes in out (len in out_len) */
int tq_engine_next(tq_engine *e, char **out, int *out_len, int *kind, int dumpopts, int raw, int ascii, int raw0);
int tq_engine_halted(tq_engine *e);
int tq_engine_halt_exit_code(tq_engine *e);
char *tq_engine_halt_message(tq_engine *e);
char *tq_engine_error(tq_engine *e);
char *tq_engine_error_position(tq_engine *e);
char *tq_engine_take_side_output(tq_engine *e);

char *tq_parse_json(const char *text, int len);
char *tq_dump_json(const char *text, int dumpopts);

typedef struct tq_parser tq_parser;
tq_parser *tq_parser_create(int flags);
void tq_parser_destroy(tq_parser *p);
void tq_parser_feed(tq_parser *p, const char *buf, int len, int is_last);
int tq_parser_next(tq_parser *p, char **out_json, char **err);

typedef struct tq_input tq_input;
tq_input *tq_input_new(void);
void tq_input_free(tq_input *in);
void tq_input_add(tq_input *in, const char *path);
void tq_input_set_parser(tq_input *in, int parser_flags, int raw, int slurp);
void tq_engine_bind_input(tq_engine *e, tq_input *in);
int tq_input_errors(tq_input *in);
int tq_input_next(tq_input *in, char **out_json, char **err);

char *tq_load_file(const char *path, int raw);
char *tq_realpath(const char *path);

int tq_run_tests(const char **lib_paths, int nlib, int verbose, int argc, char **argv);

#endif
