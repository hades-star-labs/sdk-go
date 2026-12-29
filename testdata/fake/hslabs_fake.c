// A stand-in for libhslabs.so, for the Go bindings' own tests: the same functions as hslabs.h, with no game behind
// them. Each order records its name, its arguments and send (hslabs_fake_last) and fills its outcome with marker
// values; the views return one fixed star, player and design library whose every field has a value of its own, so a
// test can tell each field from every other.
#include <hslabs.h>

#include "hslabs_fake.h"

#include <hslabs_sim.h>

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static hslabs_fake_call last;
static hslabs_result next_result = HSLABS_PLANNED;
static char next_reason[512];
static char next_reason_id[128];
static int open_clients;
static int forecast_clients;

const hslabs_fake_call *hslabs_fake_last(void) { return &last; }

void hslabs_fake_answer(hslabs_result result, const char *reason, const char *reason_id) {
    next_result = result;
    snprintf(next_reason, sizeof next_reason, "%s", reason ? reason : "");
    snprintf(next_reason_id, sizeof next_reason_id, "%s", reason_id ? reason_id : "");
}

static void record(const char *name) {
    memset(&last, 0, sizeof last);
    snprintf(last.name, sizeof last.name, "%s", name);
}

static void arg(long long value) {
    if (last.count < HSLABS_FAKE_MAX_ARGS) last.args[last.count++] = value;
}

static hslabs_result answer(int send, hslabs_outcome *outcome) {
    last.send = send;
    hslabs_result result = next_result == HSLABS_PLANNED && send ? HSLABS_SENT : next_result;
    if (outcome) {
        memset(outcome, 0, sizeof *outcome);
        outcome->result = result;
        outcome->hydrogen_fp3 = 1001;
        outcome->ships = 1002;
        outcome->visits_target = 1;
        outcome->target_star = 1003;
        outcome->credits = 1004;
        outcome->crystals = 1005;
        outcome->seconds = 1006;
        outcome->scanner = 1007;
        outcome->shipments = 1008;
        snprintf(outcome->command, sizeof outcome->command, "%s", "FakeCommand");
        snprintf(outcome->reason, sizeof outcome->reason, "%s", next_reason);
        snprintf(outcome->reason_id, sizeof outcome->reason_id, "%s", next_reason_id);
    }
    return result;
}

hslabs_result hslabs_visit_star(hslabs_client *client, int64_t star, int send, hslabs_outcome *outcome) {
    (void)client;
    record("visit_star");
    arg((long long)star);
    return answer(send, outcome);
}

hslabs_result hslabs_move_ship(hslabs_client *client, int ship, int destination, int depart_later, int send, hslabs_outcome *outcome) {
    (void)client;
    record("move_ship");
    arg((long long)ship);
    arg((long long)destination);
    arg((long long)depart_later);
    return answer(send, outcome);
}

hslabs_result hslabs_remove_last_waypoint(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("remove_last_waypoint");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_depart_now(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("depart_now");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_cancel_departure(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("cancel_departure");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_activate_module(hslabs_client *client, int ship, int slot, int target, int send, hslabs_outcome *outcome) {
    (void)client;
    record("activate_module");
    arg((long long)ship);
    arg((long long)slot);
    arg((long long)target);
    return answer(send, outcome);
}

hslabs_result hslabs_jump(hslabs_client *client, int ship, int follow, int all, int send, hslabs_outcome *outcome) {
    (void)client;
    record("jump");
    arg((long long)ship);
    arg((long long)follow);
    arg((long long)all);
    return answer(send, outcome);
}

hslabs_result hslabs_scan_sector(hslabs_client *client, int q, int r, int send, hslabs_outcome *outcome) {
    (void)client;
    record("scan_sector");
    arg((long long)q);
    arg((long long)r);
    return answer(send, outcome);
}

hslabs_result hslabs_scan_sector_with(hslabs_client *client, int scanner, int q, int r, int send, hslabs_outcome *outcome) {
    (void)client;
    record("scan_sector_with");
    arg((long long)scanner);
    arg((long long)q);
    arg((long long)r);
    return answer(send, outcome);
}

hslabs_result hslabs_finish_scan_now(hslabs_client *client, int scanner, int send, hslabs_outcome *outcome) {
    (void)client;
    record("finish_scan_now");
    arg((long long)scanner);
    return answer(send, outcome);
}

hslabs_result hslabs_claim_research(hslabs_client *client, int station, int slot, int send, hslabs_outcome *outcome) {
    (void)client;
    record("claim_research");
    arg((long long)station);
    arg((long long)slot);
    return answer(send, outcome);
}

hslabs_result hslabs_link_warp_lanes(hslabs_client *client, int hub, int other, int send, hslabs_outcome *outcome) {
    (void)client;
    record("link_warp_lanes");
    arg((long long)hub);
    arg((long long)other);
    return answer(send, outcome);
}

hslabs_result hslabs_refit_from_design(hslabs_client *client, int ship, int design, int send, hslabs_outcome *outcome) {
    (void)client;
    record("refit_from_design");
    arg((long long)ship);
    arg((long long)design);
    return answer(send, outcome);
}

hslabs_result hslabs_link_weapon(hslabs_client *client, int ship, int slot, int target, int send, hslabs_outcome *outcome) {
    (void)client;
    record("link_weapon");
    arg((long long)ship);
    arg((long long)slot);
    arg((long long)target);
    return answer(send, outcome);
}

hslabs_result hslabs_unlink_weapon(hslabs_client *client, int ship, int slot, int send, hslabs_outcome *outcome) {
    (void)client;
    record("unlink_weapon");
    arg((long long)ship);
    arg((long long)slot);
    return answer(send, outcome);
}

hslabs_result hslabs_buy_building(hslabs_client *client, const char *type, int x, int y, int pair, int second_x, int second_y, int send, hslabs_outcome *outcome) {
    (void)client;
    record("buy_building");
    snprintf(last.text, sizeof last.text, "%s", type ? type : "");
    arg((long long)x);
    arg((long long)y);
    arg((long long)pair);
    arg((long long)second_x);
    arg((long long)second_y);
    return answer(send, outcome);
}

hslabs_result hslabs_move_building(hslabs_client *client, int building, int x, int y, int send, hslabs_outcome *outcome) {
    (void)client;
    record("move_building");
    arg((long long)building);
    arg((long long)x);
    arg((long long)y);
    return answer(send, outcome);
}

hslabs_result hslabs_rename_ship(hslabs_client *client, int ship, const char *name, int send, hslabs_outcome *outcome) {
    (void)client;
    record("rename_ship");
    snprintf(last.text, sizeof last.text, "%s", name ? name : "");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_rename_object(hslabs_client *client, int object, const char *name, int send, hslabs_outcome *outcome) {
    (void)client;
    record("rename_object");
    snprintf(last.text, sizeof last.text, "%s", name ? name : "");
    arg((long long)object);
    return answer(send, outcome);
}

hslabs_result hslabs_disband_ship(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("disband_ship");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_set_module_auto_activate(hslabs_client *client, int ship, int slot, int on, int send, hslabs_outcome *outcome) {
    (void)client;
    record("set_module_auto_activate");
    arg((long long)ship);
    arg((long long)slot);
    arg((long long)on);
    return answer(send, outcome);
}

hslabs_result hslabs_install_module(hslabs_client *client, int ship, int slot, const char *type, hslabs_module_form form,
                                    int send, hslabs_outcome *outcome) {
    (void)client;
    record("install_module");
    snprintf(last.text, sizeof last.text, "%s", type ? type : "");
    arg((long long)ship);
    arg((long long)slot);
    arg((long long)form);
    return answer(send, outcome);
}

hslabs_result hslabs_swap_modules(hslabs_client *client, int ship, int slot, int other, int send, hslabs_outcome *outcome) {
    (void)client;
    record("swap_modules");
    arg((long long)ship);
    arg((long long)slot);
    arg((long long)other);
    return answer(send, outcome);
}

hslabs_result hslabs_build_ship(hslabs_client *client, const char *type, int design, int send, hslabs_outcome *outcome) {
    (void)client;
    record("build_ship");
    snprintf(last.text, sizeof last.text, "%s", type ? type : "");
    arg((long long)design);
    return answer(send, outcome);
}

hslabs_result hslabs_customize_planet(hslabs_client *client, int planet, int appearance, int send, hslabs_outcome *outcome) {
    (void)client;
    record("customize_planet");
    arg((long long)planet);
    arg((long long)appearance);
    return answer(send, outcome);
}

hslabs_result hslabs_customize_star(hslabs_client *client, int appearance, int send, hslabs_outcome *outcome) {
    (void)client;
    record("customize_star");
    arg((long long)appearance);
    return answer(send, outcome);
}

hslabs_result hslabs_rush_quantum_star_reveal(hslabs_client *client, int hours, int send, hslabs_outcome *outcome) {
    (void)client;
    record("rush_quantum_star_reveal");
    arg((long long)hours);
    return answer(send, outcome);
}

hslabs_result hslabs_refresh_quantum_star_ship(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("refresh_quantum_star_ship");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_activate_shipment_relay(hslabs_client *client, int q, int r, int level, int send, hslabs_outcome *outcome) {
    (void)client;
    record("activate_shipment_relay");
    arg((long long)q);
    arg((long long)r);
    arg((long long)level);
    return answer(send, outcome);
}

hslabs_result hslabs_activate_star_harvester(hslabs_client *client, int send, hslabs_outcome *outcome) {
    (void)client;
    record("activate_star_harvester");
    return answer(send, outcome);
}

hslabs_result hslabs_set_projectile_waypoint(hslabs_client *client, int ship, int to, int send, hslabs_outcome *outcome) {
    (void)client;
    record("set_projectile_waypoint");
    arg((long long)ship);
    arg((long long)to);
    return answer(send, outcome);
}

hslabs_result hslabs_set_artifact_permission(hslabs_client *client, int64_t contact, hslabs_artifact_permission permission,
                                             int allow, int send, hslabs_outcome *outcome) {
    (void)client;
    record("set_artifact_permission");
    arg((long long)contact);
    arg((long long)permission);
    arg((long long)allow);
    return answer(send, outcome);
}

hslabs_result hslabs_colonize_planet(hslabs_client *client, int planet, int send, hslabs_outcome *outcome) {
    (void)client;
    record("colonize_planet");
    arg((long long)planet);
    return answer(send, outcome);
}

hslabs_result hslabs_upgrade_planet(hslabs_client *client, int planet, int send, hslabs_outcome *outcome) {
    (void)client;
    record("upgrade_planet");
    arg((long long)planet);
    return answer(send, outcome);
}

hslabs_result hslabs_finish_planet_upgrade_now(hslabs_client *client, int planet, int send, hslabs_outcome *outcome) {
    (void)client;
    record("finish_planet_upgrade_now");
    arg((long long)planet);
    return answer(send, outcome);
}

hslabs_result hslabs_check_building_place(hslabs_client *client, const char *type, int x, int y, hslabs_outcome *outcome) {
    (void)client;
    record("check_building_place");
    snprintf(last.text, sizeof last.text, "%s", type ? type : "");
    arg((long long)x);
    arg((long long)y);
    return answer(0, outcome);
}

hslabs_result hslabs_unlink_warp_lane(hslabs_client *client, int hub, int send, hslabs_outcome *outcome) {
    (void)client;
    record("unlink_warp_lane");
    arg((long long)hub);
    return answer(send, outcome);
}

hslabs_result hslabs_relink_all_warp_lanes(hslabs_client *client, int send, hslabs_outcome *outcome) {
    (void)client;
    record("relink_all_warp_lanes");
    return answer(send, outcome);
}

hslabs_result hslabs_upgrade_building(hslabs_client *client, int building, int send, hslabs_outcome *outcome) {
    (void)client;
    record("upgrade_building");
    arg((long long)building);
    return answer(send, outcome);
}

hslabs_result hslabs_finish_construction_now(hslabs_client *client, int building, int send, hslabs_outcome *outcome) {
    (void)client;
    record("finish_construction_now");
    arg((long long)building);
    return answer(send, outcome);
}

hslabs_result hslabs_cancel_construction(hslabs_client *client, int building, int send, hslabs_outcome *outcome) {
    (void)client;
    record("cancel_construction");
    arg((long long)building);
    return answer(send, outcome);
}

hslabs_result hslabs_repair_ship_now(hslabs_client *client, int ship, int send, hslabs_outcome *outcome) {
    (void)client;
    record("repair_ship_now");
    arg((long long)ship);
    return answer(send, outcome);
}

hslabs_result hslabs_finish_research_now(hslabs_client *client, int station, int slot, int send, hslabs_outcome *outcome) {
    (void)client;
    record("finish_research_now");
    arg((long long)station);
    arg((long long)slot);
    return answer(send, outcome);
}

hslabs_result hslabs_finish_all_research_now(hslabs_client *client, int station, int send, hslabs_outcome *outcome) {
    (void)client;
    record("finish_all_research_now");
    arg((long long)station);
    return answer(send, outcome);
}

hslabs_result hslabs_salvage_research(hslabs_client *client, int station, int slot, int send, hslabs_outcome *outcome) {
    (void)client;
    record("salvage_research");
    arg((long long)station);
    arg((long long)slot);
    return answer(send, outcome);
}

hslabs_result hslabs_salvage_ship_artifacts(hslabs_client *client, int station, int send, hslabs_outcome *outcome) {
    (void)client;
    record("salvage_ship_artifacts");
    arg((long long)station);
    return answer(send, outcome);
}

hslabs_result hslabs_swap_research(hslabs_client *client, int station, int a, int b, int send, hslabs_outcome *outcome) {
    (void)client;
    record("swap_research");
    arg((long long)station);
    arg((long long)a);
    arg((long long)b);
    return answer(send, outcome);
}

hslabs_result hslabs_load_shipment(hslabs_client *client, int transport, int shipment, int send, hslabs_outcome *outcome) {
    (void)client;
    record("load_shipment");
    arg((long long)transport);
    arg((long long)shipment);
    return answer(send, outcome);
}

hslabs_result hslabs_unload_shipment(hslabs_client *client, int transport, int shipment, int send, hslabs_outcome *outcome) {
    (void)client;
    record("unload_shipment");
    arg((long long)transport);
    arg((long long)shipment);
    return answer(send, outcome);
}

hslabs_result hslabs_load_all_shipments(hslabs_client *client, int transport, hslabs_shipment_sort sort, int send, hslabs_outcome *outcome) {
    (void)client;
    record("load_all_shipments");
    arg((long long)transport);
    arg((long long)sort);
    return answer(send, outcome);
}

hslabs_result hslabs_load_similar_shipments(hslabs_client *client, int transport, hslabs_shipment_sort sort, int send, hslabs_outcome *outcome) {
    (void)client;
    record("load_similar_shipments");
    arg((long long)transport);
    arg((long long)sort);
    return answer(send, outcome);
}

hslabs_result hslabs_unload_all_shipments(hslabs_client *client, int transport, int send, hslabs_outcome *outcome) {
    (void)client;
    record("unload_all_shipments");
    arg((long long)transport);
    return answer(send, outcome);
}

hslabs_result hslabs_load_artifact(hslabs_client *client, int storage, int artifact, int transport, int send, hslabs_outcome *outcome) {
    (void)client;
    record("load_artifact");
    arg((long long)storage);
    arg((long long)artifact);
    arg((long long)transport);
    return answer(send, outcome);
}

hslabs_result hslabs_unload_artifact(hslabs_client *client, int storage, int artifact, int transport, int send, hslabs_outcome *outcome) {
    (void)client;
    record("unload_artifact");
    arg((long long)storage);
    arg((long long)artifact);
    arg((long long)transport);
    return answer(send, outcome);
}

hslabs_result hslabs_deposit_transfer_hydrogen(hslabs_client *client, int station, int send, hslabs_outcome *outcome) {
    (void)client;
    record("deposit_transfer_hydrogen");
    arg((long long)station);
    return answer(send, outcome);
}

hslabs_result hslabs_set_quantum_transfer(hslabs_client *client, int station, int enabled, int send, hslabs_outcome *outcome) {
    (void)client;
    record("set_quantum_transfer");
    arg((long long)station);
    arg((long long)enabled);
    return answer(send, outcome);
}

hslabs_result hslabs_swap_stored_artifacts(hslabs_client *client, int storage, int artifact, int other, int send, hslabs_outcome *outcome) {
    (void)client;
    record("swap_stored_artifacts");
    arg((long long)storage);
    arg((long long)artifact);
    arg((long long)other);
    return answer(send, outcome);
}

hslabs_result hslabs_lock_stored_artifact(hslabs_client *client, int storage, int artifact, int locked, int send, hslabs_outcome *outcome) {
    (void)client;
    record("lock_stored_artifact");
    arg((long long)storage);
    arg((long long)artifact);
    arg((long long)locked);
    return answer(send, outcome);
}
/* ---- The client, its connection and the account ---- */

static hslabs_client *const the_client = (hslabs_client *)&open_clients;
static void (*log_sink)(const char *, int, void *);
static void *log_context;
static int (*send_gate)(const hslabs_message *, void *);
static void *gate_context;
static int stopped;

int hslabs_start(const char *library, char *error, int error_size) {
    record("start");
    snprintf(last.text, sizeof last.text, "%s", library ? library : "");
    if (!library || !*library) {
        snprintf(error, (size_t)error_size, "no library");
        return -1;
    }
    return 0;
}

/* The game's tables, loaded by the first client opened and kept for the process. */
static int tables_loaded;

hslabs_result hslabs_open_client(const char *state, int report_android, hslabs_client **client,
                                 hslabs_outcome *outcome) {
    record("open_client");
    snprintf(last.text, sizeof last.text, "%s", state ? state : "");
    arg(report_android);
    hslabs_result result = answer(0, outcome);
    if (result != HSLABS_OK) return result;
    open_clients++;
    tables_loaded = 1;
    *client = the_client;
    return HSLABS_OK;
}

void hslabs_close_client(hslabs_client *client) {
    record("close_client");
    if (client == (hslabs_client *)&forecast_clients) {
        forecast_clients--;
    } else if (client) {
        open_clients--;
    }
}

int hslabs_has_account(hslabs_client *client) { return client ? 1 : 0; }

hslabs_result hslabs_connect(hslabs_client *client, hslabs_outcome *outcome) {
    (void)client;
    record("connect");
    return answer(1, outcome);
}

void hslabs_step(hslabs_client *client) {
    (void)client;
    record("step");
}

static int status_asked, visit_stopped;

int hslabs_connection_state(hslabs_client *client, hslabs_connection *connection) {
    if (!client) return -1;
    memset(connection, 0, sizeof *connection);
    connection->connected = 1;
    connection->logged_in = 1;
    connection->stars_loaded = 4001;
    connection->in_transition = 1;
    connection->star = 4002;
    connection->quantum_star = 4003;
    connection->lost = 1;
    connection->lost_reason = 4004;
    connection->lost_final = 1;
    connection->maintenance = 1;
    connection->reload_requested = 1;
    snprintf(connection->lost_text, sizeof connection->lost_text, "lost for a test");
    /* The status and a refused visit once asked for and given up. */
    connection->status_received = status_asked;
    connection->white_star_count = status_asked ? 2 : 0;
    connection->white_stars[0] = status_asked ? 4005 : 0;
    connection->white_stars[1] = status_asked ? 4006 : 0;
    connection->visit_refused = visit_stopped;
    return 0;
}

hslabs_result hslabs_stop_visit(hslabs_client *client, hslabs_outcome *outcome) {
    (void)client;
    record("stop_visit");
    visit_stopped = 1;
    return answer(1, outcome);
}

hslabs_result hslabs_ask_star_status(hslabs_client *client, int send, hslabs_outcome *outcome) {
    (void)client;
    record("ask_star_status");
    status_asked = send;
    return answer(send, outcome);
}

hslabs_result hslabs_ask_held_orders(hslabs_client *client, int64_t star, int send, hslabs_outcome *outcome) {
    (void)client;
    record("ask_held_orders");
    arg((long long)star);
    return answer(send, outcome);
}

hslabs_result hslabs_ask_members(hslabs_client *client, int64_t corporation, int send, hslabs_outcome *outcome) {
    (void)client;
    record("ask_members");
    arg((long long)corporation);
    return answer(send, outcome);
}

/* Two held orders, two members, 70 fight events (more than one batch) and one tally, each field its own value. */
hslabs_result hslabs_read_held_orders(hslabs_client *client, hslabs_held_order *orders, int capacity, int *count,
                                      int *answers) {
    if (!client) return HSLABS_NO_STAR;
    *count = 2;
    *answers = 3;
    for (int i = 0; i < 2 && i < capacity && orders; i++) {
        orders[i].subtick = 5001 + i;
        orders[i].player = 5003 + i;
        snprintf(orders[i].command, sizeof orders[i].command, "%s", i ? "ActivateModule" : "SetStaticObjectWaypoint");
        orders[i].target = i ? -1 : 5005;
    }
    return HSLABS_OK;
}

hslabs_result hslabs_read_member_levels(hslabs_client *client, int64_t *players, int *levels, int capacity, int *count,
                                        int *answers) {
    if (!client) return HSLABS_NO_STAR;
    *count = 2;
    *answers = 1;
    for (int i = 0; i < 2 && i < capacity; i++) {
        if (players) players[i] = 6001 + i;
        if (levels) levels[i] = 10 + i;
    }
    return HSLABS_OK;
}

/* The replay: on, and the keep it was given. */
static int replay_on;
static double replay_keep;

struct hslabs_replay {
    int64_t star;
    double clock;
};

void hslabs_record_replay(hslabs_client *client, int on, double keep_seconds) {
    (void)client;
    record("record_replay");
    arg(on);
    arg((int64_t)keep_seconds);
    replay_on = on;
    replay_keep = keep_seconds;
}

hslabs_result hslabs_read_replay(hslabs_client *client, hslabs_replay **replay) {
    *replay = NULL;
    if (!client || !replay_on) return HSLABS_NOT_FOUND;
    *replay = malloc(sizeof **replay);
    if (!*replay) return HSLABS_FAILED;
    (*replay)->star = 8001;
    (*replay)->clock = 12.5 + replay_keep;
    return HSLABS_OK;
}

hslabs_result hslabs_read_replay_now(hslabs_client *client, hslabs_replay **replay) {
    *replay = NULL;
    if (!client) return HSLABS_NO_STAR;
    *replay = malloc(sizeof **replay);
    if (!*replay) return HSLABS_FAILED;
    (*replay)->star = 8002;
    (*replay)->clock = 0;
    return HSLABS_OK;
}

void hslabs_free_replay(hslabs_replay *replay) { free(replay); }

void hslabs_replay_info(const hslabs_replay *replay, int64_t *star, double *clock) {
    *star = replay->star;
    *clock = replay->clock;
}

const char *hslabs_replay_json(const hslabs_replay *replay) {
    (void)replay;
    return "{\"frames\":[]}";
}

static int fights_on, fight_events_left, departures_left;

void hslabs_record_fights(hslabs_client *client, int on) {
    (void)client;
    record("record_fights");
    arg(on);
    fights_on = on;
    fight_events_left = on ? 70 : 0;
    departures_left = 0;
}

hslabs_result hslabs_take_fight_events(hslabs_client *client, hslabs_fight_event *events, int capacity, int *count) {
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    while (fight_events_left > 0 && *count < capacity) {
        hslabs_fight_event *e = &events[(*count)++];
        memset(e, 0, sizeof *e);
        e->kind = fight_events_left % 4;
        snprintf(e->ship, sizeof e->ship, "Battleship");
        e->level = 7001;
        e->owner = 7002;
        e->by = 7003;
        e->cost = 7004;
        fight_events_left--;
    }
    return HSLABS_OK;
}

hslabs_result hslabs_take_fight_tallies(hslabs_client *client, hslabs_fight_tally *tallies, int capacity, int *count) {
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    if (!fights_on || capacity < 1) return HSLABS_OK;
    tallies[0] = (hslabs_fight_tally){8001, 8002, 8003, 8004, 8005, 8006, 8007};
    *count = 1;
    return HSLABS_OK;
}

static int account_call(const char *name, const char *state, const char *code, int (*stop)(void *), void *context,
                        char *error, int error_size) {
    record(name);
    snprintf(last.text, sizeof last.text, "%s|%s", state ? state : "", code ? code : "");
    stopped = stop && stop(context) ? 1 : 0;
    if (stopped) {
        snprintf(error, (size_t)error_size, "stopped");
        return -1;
    }
    if (next_result != HSLABS_PLANNED) {
        snprintf(error, (size_t)error_size, "%s", next_reason);
        return -1;
    }
    return 0;
}

int hslabs_link_device(const char *state, const char *code, int (*stop)(void *context), void *context, char *error,
                       int error_size) {
    return account_call("link_device", state, code, stop, context, error, error_size);
}

int hslabs_create_account(const char *state, int (*stop)(void *context), void *context, char *error, int error_size) {
    return account_call("create_account", state, "", stop, context, error, error_size);
}

// The fake records the state and the ticket's first bytes in hex.
int hslabs_sign_in_with_steam_ticket(const char *state, const void *ticket, size_t ticket_size,
                                     int (*stop)(void *context), void *context, char *error, int error_size) {
    char hex[2 * 64 + 1] = "";
    const unsigned char *bytes = ticket;
    for (size_t i = 0; bytes && i < ticket_size && i < 64; i++) snprintf(hex + 2 * i, 3, "%02x", bytes[i]);
    return account_call("sign_in_with_steam_ticket", state, hex, stop, context, error, error_size);
}

int hslabs_export_account(const char *state, char *login, int login_size, char *error, int error_size) {
    record("export_account");
    snprintf(last.text, sizeof last.text, "%s", state ? state : "");
    if (next_result != HSLABS_PLANNED) {
        snprintf(error, (size_t)error_size, "%s", next_reason);
        return -1;
    }
    snprintf(login, (size_t)login_size, "%s", "5629499534213120:3f2b8c1e-9d4a-4e6b-a1c7-58e0d2f4b9a3");
    return 0;
}

// The fake's startup key is the text FAKE-STARTUP-KEY.
int hslabs_startup_key_fingerprint(char *out, int out_size, char *error, int error_size) {
    record("startup_key_fingerprint");
    if (next_result != HSLABS_PLANNED) {
        snprintf(error, (size_t)error_size, "%s", next_reason);
        return -1;
    }
    snprintf(out, (size_t)out_size, "%s", "0123456789ab");
    return 0;
}

int hslabs_holds_startup_key(const void *data, size_t size, char *error, int error_size) {
    static const char key[] = "FAKE-STARTUP-KEY";
    record("holds_startup_key");
    if (next_result != HSLABS_PLANNED) {
        snprintf(error, (size_t)error_size, "%s", next_reason);
        return -1;
    }
    const char *bytes = data;
    for (size_t at = 0; at + sizeof key - 1 <= size; at++) {
        if (memcmp(bytes + at, key, sizeof key - 1) == 0) return 1;
    }
    return 0;
}

int hslabs_fake_stopped(void) { return stopped; }

void hslabs_set_log(void (*sink)(const char *line, int from_client, void *context), void *context) {
    log_sink = sink;
    log_context = context;
}

void hslabs_fake_log(const char *line, int from_client) {
    if (log_sink) log_sink(line, from_client, log_context);
}

void hslabs_set_send_gate(int (*gate)(const hslabs_message *message, void *context), void *context) {
    send_gate = gate;
    gate_context = context;
}

static void (*message_listener)(const hslabs_connection_message *message, void *context);
static void *listener_context;

void hslabs_set_message_listener(void (*listener)(const hslabs_connection_message *message, void *context), void *context) {
    message_listener = listener;
    listener_context = context;
}

int hslabs_fake_listen(int from_server, int type, const char *name, const uint8_t *bytes, int size, int wire_bytes,
                    int withheld) {
    if (!message_listener) return -1;
    hslabs_connection_message message = {from_server, type, name, bytes, size, wire_bytes, withheld};
    message_listener(&message, listener_context);
    return 0;
}

int hslabs_fake_gate(int type, const char *name, const char *command, int target) {
    if (!send_gate) return -1;
    hslabs_message message = {type, name, command, target};
    return send_gate(&message, gate_context);
}

/* ---- Orders with more than numbers ---- */

hslabs_result hslabs_set_miner_program(hslabs_client *client, int miner, const int *sectors, int count, int send,
                                       hslabs_outcome *outcome) {
    (void)client;
    record("set_miner_program");
    arg(miner);
    arg(count);
    for (int i = 0; i < 2 * count; i++) arg(sectors[i]);
    return answer(send, outcome);
}

int hslabs_designs_for_ship(hslabs_client *client, int ship, int *designs, int capacity) {
    if (!client) return -1;
    record("designs_for_ship");
    arg(ship);
    arg(capacity);
    if (capacity >= 2) {
        designs[0] = 6001;
        designs[1] = 6002;
    }
    return 2;
}

int hslabs_quantum_star_jump_cost(hslabs_client *client, int ship, int red_star_level) {
    record("quantum_star_jump_cost");
    arg(ship);
    arg(red_star_level);
    return client && ship >= 0 ? 6100 : -1;
}

/* ---- Views: one star of one ship and one object, one player, one design ---- */

struct hslabs_star_view {
    int freed;
};
struct hslabs_designs_view {
    int freed;
};
static struct hslabs_star_view the_star;
static struct hslabs_designs_view the_designs;

hslabs_result hslabs_read_star(hslabs_client *client, hslabs_star_view **view) {
    *view = NULL;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    *view = &the_star;
    return HSLABS_OK;
}

hslabs_result hslabs_read_leg(hslabs_client *client, int from, int to, hslabs_leg *leg, int *hubs, int capacity) {
    static const int path[] = {865, 850};
    memset(leg, 0, sizeof *leg);
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (from != 333 || to != 850) return HSLABS_NOT_FOUND;
    for (int i = 0; hubs && i < capacity && i < 2; i++) hubs[i] = path[i];
    leg->distance = 7001;
    leg->straight = 7002;
    leg->crosses_unexplored = 1;
    leg->hubs = 2;
    return HSLABS_OK;
}

hslabs_result hslabs_read_tables_checksum(hslabs_client *client, char checksum[33]) {
    checksum[0] = 0;
    if (!client) return HSLABS_NOT_FOUND;
    if (next_result != HSLABS_PLANNED) return next_result;
    snprintf(checksum, 33, "%s", "0123456789abcdef0123456789abcdef");
    return HSLABS_OK;
}

hslabs_result hslabs_crystals_for_seconds_in_tables(int seconds, int *crystals) {
    *crystals = 0;
    if (!tables_loaded) return HSLABS_NOT_FOUND;
    *crystals = seconds / 60 + 1;
    return HSLABS_OK;
}

hslabs_result hslabs_crystals_for_seconds(hslabs_client *client, int seconds, int *crystals) {
    *crystals = 0;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    *crystals = seconds / 60 + 1;
    return HSLABS_OK;
}

hslabs_result hslabs_read_move_path(hslabs_client *client, int ship, int destination, int *hubs, int capacity,
                                    int *count) {
    static const int path[] = {865, 850};
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (ship != 333 || destination != 850) return HSLABS_REFUSED;
    for (int i = 0; hubs && i < capacity && i < 2; i++) hubs[i] = path[i];
    *count = 2;
    return HSLABS_OK;
}

hslabs_result hslabs_read_sector_at(hslabs_client *client, int x, int y, int *q, int *r) {
    *q = *r = 0;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (x < 0) return HSLABS_REFUSED;
    *q = x / 1000;
    *r = y / 1000;
    return HSLABS_OK;
}

hslabs_result hslabs_read_drone_sectors(hslabs_client *client, int q, int r, int *qs, int *rs, int capacity,
                                        int *count) {
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (q != 1 || r != -1) return HSLABS_NOT_FOUND;
    static const int reachQ[] = {1, 0}, reachR[] = {-1, 0};
    for (int i = 0; i < capacity && i < 2; i++) {
        if (qs) qs[i] = reachQ[i];
        if (rs) rs[i] = reachR[i];
    }
    *count = 2;
    return HSLABS_OK;
}

hslabs_result hslabs_read_design_hold(hslabs_client *client, int ship, int design, int *hold) {
    *hold = 0;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (ship != 333 || design != 2) return HSLABS_NOT_FOUND;
    *hold = 7;
    return HSLABS_OK;
}

hslabs_result hslabs_read_counter(hslabs_client *client, int *counter) {
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    *counter = 5001;
    return HSLABS_OK;
}

void hslabs_free_star(hslabs_star_view *view) { (void)view; }

/* Fast-forwards: while on, one waits to be taken, with two states. */
static int fast_forwards_on, fast_forward_waiting;
struct hslabs_fast_forward {
    int freed;
};
static struct hslabs_fast_forward the_fast_forward;
/* A rebuilt star's fast-forward: the client's, with no arrival. */
static struct hslabs_fast_forward the_rebuilt_fast_forward;

void hslabs_record_fast_forwards(hslabs_client *client, int on) {
    (void)client;
    record("record_fast_forwards");
    arg(on);
    fast_forwards_on = on;
    fast_forward_waiting = on;
}

hslabs_result hslabs_take_fast_forward(hslabs_client *client, hslabs_fast_forward **fast_forward) {
    *fast_forward = NULL;
    if (!client || !fast_forward_waiting) return HSLABS_NOT_FOUND;
    fast_forward_waiting = 0;
    *fast_forward = &the_fast_forward;
    return HSLABS_OK;
}

void hslabs_free_fast_forward(hslabs_fast_forward *fast_forward) { (void)fast_forward; }

void hslabs_fast_forward_info(const hslabs_fast_forward *fast_forward, int64_t *star, int64_t *arrived_ms,
                              int *seconds, int *steps, int *states) {
    *star = 9501;
    *arrived_ms = fast_forward == &the_rebuilt_fast_forward ? 0 : 1797760000123;
    *seconds = 3600;
    *steps = 9502;
    *states = 2;
}

hslabs_result hslabs_fast_forward_state(const hslabs_fast_forward *fast_forward, int index, int *seconds_in,
                                        hslabs_star_view **star) {
    (void)fast_forward;
    *star = NULL;
    *seconds_in = 0;
    if (index < 0 || index > 1) return HSLABS_NOT_FOUND;
    *seconds_in = index * 3600;
    *star = &the_star;
    return HSLABS_OK;
}

void hslabs_star_info(const hslabs_star_view *view, hslabs_star *star) {
    (void)view;
    memset(star, 0, sizeof *star);
    star->id = 5001;
    star->type = 2;
    star->owner = 5002;
    star->subtick = 5003;
    star->ship_count = 1;
    star->object_count = 1;
    star->sector_count = 1;
    star->counter = 5004;
    star->has_anomaly = 1;
    star->anomaly_id = 5005;
    star->anomaly_x = 5006;
    star->anomaly_y = 5007;
    star->anomaly_in_sector = 1;
    star->anomaly_q = 5008;
    star->anomaly_r = 5009;
    star->access_count = 1;
    star->player_count = 1;
    star->log_count = 1;
    star->quantum = 1;
    star->quantum_level = 5020;
    star->quantum_alliance = 5021;
    star->quantum_ticks_to_reveal = 5022;
    star->quantum_ticks_to_conceal = 5023;
    star->quantum_days_per_reveal = 5024;
    star->quantum_hours_rushed = 5025;
    star->quantum_supernova = 5026;
    star->quantum_last_total_hydrogen = 5027;
    star->quantum_last_collected_hydrogen = 5028;
    star->quantum_shipment_multiplier_fp = 5029;
    star->quantum_shipments_collected = 5030;
    star->quantum_bases_destroyed = 5031;
    star->quantum_show_ice_planet = 1;
    star->gate_count = 1;
    star->red_star_scanner_level = 5032;
    snprintf(star->name, sizeof star->name, "%s", "XYZ-5033");
}

static void info(hslabs_player_info *out, int base) {
    memset(out, 0, sizeof *out);
    out->id = base;
    snprintf(out->name, sizeof out->name, "Player %d", base);
    out->red_star_level = base + 1;
}

int hslabs_star_player(const hslabs_star_view *view, int index, hslabs_player_info *player) {
    (void)view;
    if (index != 0) return -1;
    info(player, 5040);
    return 0;
}

int hslabs_star_quantum_gate(const hslabs_star_view *view, int index, hslabs_quantum_gate *gate) {
    (void)view;
    if (index != 0) return -1;
    memset(gate, 0, sizeof *gate);
    gate->object = 5050;
    gate->has_member = 1;
    info(&gate->member, 5051);
    gate->boosts = 1;
    return 0;
}

int hslabs_star_log_entry(const hslabs_star_view *view, int index, hslabs_log_entry *entry) {
    (void)view;
    if (index != 0) return -1;
    memset(entry, 0, sizeof *entry);
    snprintf(entry->type, sizeof entry->type, "PlayerJoined");
    entry->time = 5060;
    entry->has_player = 1;
    info(&entry->player, 5061);
    entry->player_id = 5063;
    entry->object = 5064;
    entry->data = 5065;
    entry->x = 5066;
    entry->y = 5067;
    entry->channel = 5068;
    return 0;
}

int hslabs_star_player_with_access(const hslabs_star_view *view, int index, int64_t *player) {
    (void)view;
    if (index != 0) return -1;
    *player = 5010;
    return 0;
}

static int one(int index) { return index == 0 ? 0 : -1; }

int hslabs_star_sector(const hslabs_star_view *view, int sector, hslabs_sector *out) {
    (void)view;
    if (one(sector)) return -1;
    memset(out, 0, sizeof *out);
    out->q = 5101;
    out->r = 5102;
    out->x = 5103;
    out->y = 5104;
    out->explored = 1;
    out->cerberus = 1;
    out->scanned_by = 5105;
    out->scan_seconds_left = 5106;
    out->has_data = 1;
    out->data_index = 5107;
    snprintf(out->data_name, sizeof out->data_name, "SL4_1");
    out->planet_type_count = 1;
    out->bases = 5108;
    out->blue_star_anomaly = 1;
    out->body_count = 1;
    out->field_count = 1;
    out->building_count = 1;
    out->scannable = 1;
    out->next_field_ticks = 5109;
    return 0;
}

int hslabs_star_sector_planet_type(const hslabs_star_view *view, int sector, int index, char *out, int size) {
    (void)view;
    if (one(sector) || one(index) || !out || size <= 0) return -1;
    snprintf(out, (size_t)size, "gas_lv2");
    return 0;
}

int hslabs_star_sector_body(const hslabs_star_view *view, int sector, int index, int *id) {
    (void)view;
    if (one(sector) || one(index)) return -1;
    *id = 5111;
    return 0;
}

int hslabs_star_sector_field(const hslabs_star_view *view, int sector, int index, int *id) {
    (void)view;
    if (one(sector) || one(index)) return -1;
    *id = 5112;
    return 0;
}

int hslabs_star_sector_building(const hslabs_star_view *view, int sector, int index, int *id) {
    (void)view;
    if (one(sector) || one(index)) return -1;
    *id = 5113;
    return 0;
}

int hslabs_star_ship(const hslabs_star_view *view, int ship, hslabs_ship *out) {
    (void)view;
    if (one(ship)) return -1;
    memset(out, 0, sizeof *out);
    out->id = 5201;
    out->owner = 5202;
    snprintf(out->type, sizeof out->type, "Transport");
    out->level = 5203;
    out->drone = 1;
    out->x = 5204;
    out->y = 5205;
    out->hp = 5206;
    out->max_hp = 5207;
    out->docked_at = 5208;
    out->travelling = 1;
    out->preparing_to_depart = 1;
    out->waypoint_count = 1;
    out->cargo_count = 1;
    out->module_count = 1;
    out->miner = 1;
    out->wears_count = 1;
    out->slot_count = 1;
    out->hold_used = 5210;
    out->hold_size = 5211;
    out->shipment_drone = 1;
    out->drone_hydrogen = 5212;
    out->drone_seconds_left = 5213;
    out->white_star_only = 1;
    out->refittable = 1;
    out->hydrogen_per_5000 = 5221;
    out->rush_discount = 5222;
    out->has_drone_bay = 1;
    out->drone_bay_slot = 5223;
    out->drone_bay_hold = 5224;
    out->drone_bay_launch_hydrogen = 5225;
    out->has_drone_payout = 1;
    out->drone_payout_percent = 5226;
    out->has_drone_root = 1;
    out->drone_root_x = 5227;
    out->drone_root_y = 5228;
    return 0;
}

int hslabs_star_ship_waypoint(const hslabs_star_view *view, int ship, int index, hslabs_waypoint *out) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    *out = (hslabs_waypoint){5301, 5302, 5303};
    return 0;
}

static void shipment(hslabs_shipment *out, int base) {
    memset(out, 0, sizeof *out);
    out->id = base;
    out->destination = base + 1;
    out->reward = base + 2;
    out->slots = base + 3;
    out->relic = 1;
    out->artifact_level = base + 4;
    out->pickup_restricted_to = base + 5;
    out->resource_type = base + 6;
    out->paid_crystal = 1;
    out->ever_boosted = 1;
    out->artifact_slot_type = base + 7;
    snprintf(out->artifact_slot_type_name, sizeof out->artifact_slot_type_name, "Weapon");
    out->artifact_credit_reward = base + 8;
    out->artifact_research_seconds = base + 9;
    out->artifact_yield = base + 10;
    out->quantum_artifact = 1;
    out->quantum_boosted = 1;
    out->quantum_credits = base + 11;
    out->origin = base + 12;
}

int hslabs_star_ship_cargo(const hslabs_star_view *view, int ship, int index, hslabs_shipment *out) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    shipment(out, 5401);
    return 0;
}

int hslabs_star_ship_module(const hslabs_star_view *view, int ship, int index, hslabs_module *out) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    memset(out, 0, sizeof *out);
    snprintf(out->type, sizeof out->type, "MiningBoost");
    out->slot = 5501;
    out->level = 5502;
    out->cooldown_ticks = 5503;
    out->active_ticks = 5504;
    out->ready = 1;
    snprintf(out->not_ready, sizeof out->not_ready, "not ready for a test");
    snprintf(out->not_ready_id, sizeof out->not_ready_id, "TID_TEST");
    out->speeds_mining = 1;
    out->unlocked = 1;
    out->launches_drone = 1;
    out->needs_target = 1;
    return 0;
}

int hslabs_star_ship_miner(const hslabs_star_view *view, int ship, hslabs_miner *out) {
    (void)view;
    if (one(ship)) return -1;
    *out = (hslabs_miner){1, 5601, 5602, 5603, 5604, 5605, 1, 5606, 1, 1};
    return 0;
}

int hslabs_star_ship_program(const hslabs_star_view *view, int ship, int index, int *q, int *r) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    *q = 5607;
    *r = 5608;
    return 0;
}

int hslabs_star_ship_wears(const hslabs_star_view *view, int ship, int index, int *design) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    *design = 5609;
    return 0;
}

int hslabs_star_ship_slot(const hslabs_star_view *view, int ship, int index, int *slot_type) {
    (void)view;
    if (one(ship) || one(index)) return -1;
    *slot_type = 5610;
    return 0;
}

int hslabs_star_object(const hslabs_star_view *view, int object, hslabs_object *out) {
    (void)view;
    if (one(object)) return -1;
    memset(out, 0, sizeof *out);
    out->id = 5701;
    out->owner = 5702;
    snprintf(out->object_class, sizeof out->object_class, "LogicSpaceBuilding");
    snprintf(out->type, sizeof out->type, "ResearchStation");
    out->x = 5703;
    out->y = 5704;
    out->shipment_count = 1;
    out->stores_artifacts = 1;
    out->stored_count = 1;
    out->under_construction = 1;
    out->warp_lane = 1;
    out->lane_linked_to = 5705;
    out->lane_last_linked_to = 5706;
    out->lane_activation_ticks = 5707;
    out->research_station = 1;
    out->research_count = 1;
    out->in_sector = 1;
    out->sector_q = 5708;
    out->sector_r = 5709;
    out->lane_activation_seconds = 5710;
    out->has_level = 1;
    out->level = 5740;
    out->construction_seconds_left = 5741;
    out->construction_seconds_in_all = 5742;
    out->scanner = 1;
    out->scanning = 1;
    out->scan_q = 5743;
    out->scan_r = 5744;
    out->scan_ticks_left = 5745;
    out->scan_seconds_left = 5746;
    out->scan_seconds = 5747;
    out->moon = 1;
    out->moon_size = 5748;
    out->moon_planet = 5749;
    out->orbit_x = 5750;
    out->orbit_y = 5751;
    out->orbit_radius = 5752;
    out->orbit_angle = 5753;
    out->orbit_period_seconds = 5754;
    out->has_hydrogen_left = 1;
    out->hydrogen_left = 5755;
    out->hydrogen_left_fp3 = 5755123;
    out->makes_shipments = 1;
    out->max_shipments = 5756;
    out->holds_shipments = 1;
    out->free_room = 5771;
    out->dock_x = 5772;
    out->dock_y = 5773;
    out->has_shipment_timer = 1;
    out->shipment_ticks_to_next = 5774;
    out->shipment_period_seconds = 5775;
    out->shipment_generating = 1;
    out->can_make_shipments_now = 1;
    out->storage_max = 5757;
    out->transfer = 1;
    out->transfer_hydrogen_deposit = 5758;
    out->transfer_auto = 1;
    out->artifact_boost = 1;
    out->boost_max = 5759;
    out->boost_count = 5760;
    out->cerberus_base = 1;
    out->base_hp = 5761;
    out->base_shield = 5762;
    out->base_vulnerable = 1;
    info(&out->base_vulnerable_to, 5763);
    out->upgrading = 1;
    return 0;
}

int hslabs_star_object_shipment(const hslabs_star_view *view, int object, int index, hslabs_shipment *out) {
    (void)view;
    if (one(object) || one(index)) return -1;
    shipment(out, 5711);
    return 0;
}

int hslabs_star_object_stored(const hslabs_star_view *view, int object, int index, hslabs_stored_artifact *out) {
    (void)view;
    if (one(object) || one(index)) return -1;
    out->position = 5721;
    out->locked = 1;
    shipment(&out->artifact, 5722);
    return 0;
}

int hslabs_star_object_research(const hslabs_star_view *view, int object, int index, hslabs_research_slot *out) {
    (void)view;
    if (one(object) || one(index)) return -1;
    memset(out, 0, sizeof *out);
    out->slot = 5731;
    out->has_artifact = 1;
    shipment(&out->artifact, 5732);
    out->ticks_left = 5738;
    out->under_research = 1;
    out->ready_to_collect = 1;
    return 0;
}

hslabs_result hslabs_read_player(hslabs_client *client, hslabs_player *player) {
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    memset(player, 0, sizeof *player);
    player->id = 5801;
    player->home_star = 5802;
    player->credits = 5803;
    player->hydrogen_fp3 = 5804;
    snprintf(player->name, sizeof player->name, "Tester");
    player->level = 5805;
    player->xp = 5806;
    player->level_xp = 5807;
    player->next_level_xp = 5808;
    player->credit_cap = 5809;
    player->hydrogen = 5810;
    player->hydrogen_cap = 5811;
    player->credits_per_hour = 5812;
    player->hydrogen_per_hour = 5813;
    player->next_income_seconds = 5814;
    player->crystals = 5815;
    player->ships = 5816;
    player->ship_slots = 5817;
    return HSLABS_OK;
}

hslabs_result hslabs_read_designs(hslabs_client *client, hslabs_designs_view **designs) {
    *designs = NULL;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    *designs = &the_designs;
    return HSLABS_OK;
}

void hslabs_free_designs(hslabs_designs_view *designs) { (void)designs; }

int hslabs_designs_count(const hslabs_designs_view *designs) { return designs ? 1 : 0; }

int hslabs_designs_design(const hslabs_designs_view *designs, int design, hslabs_design *out) {
    (void)designs;
    if (one(design)) return -1;
    memset(out, 0, sizeof *out);
    out->index = 5901;
    snprintf(out->name, sizeof out->name, " Mining ");
    snprintf(out->ship_type, sizeof out->ship_type, "Miner");
    out->module_count = 1;
    return 0;
}

int hslabs_designs_module(const hslabs_designs_view *designs, int design, int index, hslabs_design_module *out) {
    (void)designs;
    if (one(design) || one(index)) return -1;
    memset(out, 0, sizeof *out);
    out->slot = 5902;
    snprintf(out->type, sizeof out->type, "HydroReplicator");
    out->quantum_type = 5903;
    return 0;
}

struct hslabs_info_view {
    int freed;
};
static struct hslabs_info_view the_info;

hslabs_result hslabs_read_info(hslabs_client *client, int object, hslabs_info_view **info) {
    record("read_info");
    arg(object);
    *info = NULL;
    if (!client) return HSLABS_NO_STAR;
    if (object < 0) return HSLABS_NOT_FOUND;
    if (next_result != HSLABS_PLANNED) return next_result;
    *info = &the_info;
    return HSLABS_OK;
}

void hslabs_free_info(hslabs_info_view *info) { (void)info; }

int hslabs_info_count(const hslabs_info_view *info) { return info ? 1 : 0; }

int hslabs_info_row_at(const hslabs_info_view *info, int index, hslabs_info_row *out) {
    (void)info;
    if (one(index)) return -1;
    memset(out, 0, sizeof *out);
    snprintf(out->label, sizeof out->label, "TID_LABEL");
    snprintf(out->description, sizeof out->description, "TID_LABEL_DESCR");
    snprintf(out->unit, sizeof out->unit, "TID_PER_DAY");
    out->kind = 3;
    out->now = 5951;
    out->has_next = 1;
    out->next = 5952;
    out->of = 5953;
    out->resource = 1;
    out->boosted = 1;
    out->upgrade_only = 1;
    return 0;
}

struct hslabs_tables_view {
    int unused;
};
static struct hslabs_tables_view the_tables;

hslabs_result hslabs_read_tables(hslabs_client *client, hslabs_tables_view **tables) {
    *tables = NULL;
    if (!client) return HSLABS_FAILED;
    if (next_result != HSLABS_PLANNED) return next_result;
    *tables = &the_tables;
    return HSLABS_OK;
}

void hslabs_free_tables(hslabs_tables_view *tables) { (void)tables; }

void hslabs_tables_info(const hslabs_tables_view *tables, hslabs_tables *out) {
    memset(out, 0, sizeof *out);
    if (!tables) return;
    out->sector_row_count = 1;
    out->planet_type_count = 1;
    out->building_type_count = 1;
    out->planet_upgrade_count = 1;
    snprintf(out->red_star_scanner, sizeof out->red_star_scanner, "RedStarScanner");
    out->hydrogen_unit = 1000;
}

int hslabs_tables_sector_row(const hslabs_tables_view *tables, int row, hslabs_sector_row *out) {
    if (!tables || one(row)) return -1;
    memset(out, 0, sizeof *out);
    out->index = 6001;
    snprintf(out->name, sizeof out->name, "SL4_1");
    out->weight = 6002;
    out->min_scanner_level = 6003;
    out->blue_star_anomaly = 1;
    out->planet_type_count = 1;
    out->moons = 6004;
    out->asteroids_max = 6005;
    out->hydrogen_per_day = 6006;
    out->bases = 6007;
    out->has_base_model = 1;
    snprintf(out->base_model, sizeof out->base_model, "base_model");
    return 0;
}

int hslabs_tables_sector_row_planet_type(const hslabs_tables_view *tables, int row, int index, char *type, int capacity) {
    if (!tables || one(row) || one(index)) return -1;
    snprintf(type, (size_t)capacity, "gas_lv2");
    return 0;
}

int hslabs_tables_planet_type(const hslabs_tables_view *tables, int type, hslabs_planet_type *out) {
    if (!tables || one(type)) return -1;
    memset(out, 0, sizeof *out);
    snprintf(out->name, sizeof out->name, "gas_lv2");
    out->colonize_cost = 6011;
    out->model_count = 1;
    out->storage_count = 2;
    return 0;
}

int hslabs_tables_planet_type_model(const hslabs_tables_view *tables, int type, int index, char *model, int capacity) {
    if (!tables || one(type) || one(index)) return -1;
    snprintf(model, (size_t)capacity, "Gas_Model");
    return 0;
}

int hslabs_tables_planet_type_storage(const hslabs_tables_view *tables, int type, int level, int *storage) {
    if (!tables || one(type) || level < 0 || level > 1) return -1;
    *storage = 6012 + level;
    return 0;
}

int hslabs_tables_building_type(const hslabs_tables_view *tables, int type, hslabs_building_type *out) {
    if (!tables || one(type)) return -1;
    memset(out, 0, sizeof *out);
    snprintf(out->name, sizeof out->name, "Scanner");
    out->levels = 6021;
    out->separate_per_level = 1;
    out->level_count = 1;
    return 0;
}

int hslabs_tables_building_level(const hslabs_tables_view *tables, int type, int level, hslabs_building_level *out) {
    if (!tables || one(type) || one(level)) return -1;
    *out = (hslabs_building_level){6022, 6023, 6024, 6025, -1};
    return 0;
}

int hslabs_tables_planet_upgrade(const hslabs_tables_view *tables, int level, hslabs_planet_upgrade *out) {
    if (!tables || one(level)) return -1;
    *out = (hslabs_planet_upgrade){6031, 6032, 6033};
    return 0;
}

hslabs_result hslabs_quote_building(hslabs_client *client, const char *type, hslabs_building_quote *quote) {
    memset(quote, 0, sizeof *quote);
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    if (strcmp(type, "Scanner") != 0) return HSLABS_REFUSED;
    *quote = (hslabs_building_quote){6041, 6042, 6043};
    return HSLABS_OK;
}

/* ---- Rebuilt stars ----
 * A message's first byte names its kind; the second its star. The star a snapshot sets up starts at tick 10 and
 * holds one Battleship; each scheduled orders message's bytes after the second are ticks, the order at tick 12 one the
 * star does not take. */

/* Exports: a star's message exports three bytes of save data, a player's none; others are not found. */
struct hslabs_recorded_export {
    int star;
};
static const uint8_t fake_save_data[3] = {7, 8, 9};

hslabs_result hslabs_export_recorded_message(const uint8_t *bytes, int size, hslabs_recorded_export **exported) {
    *exported = NULL;
    if (!bytes || size < 2) return HSLABS_NOT_FOUND;
    if (bytes[0] == HSLABS_RECORDED_OTHER && bytes[1] == 1) return HSLABS_FAILED;
    if (bytes[0] != HSLABS_RECORDED_STAR_DATA && bytes[0] != HSLABS_RECORDED_PLAYER_UPDATE) return HSLABS_NOT_FOUND;
    *exported = malloc(sizeof **exported);
    if (!*exported) return HSLABS_FAILED;
    (*exported)->star = bytes[0] == HSLABS_RECORDED_STAR_DATA;
    return HSLABS_OK;
}

void hslabs_free_recorded_export(hslabs_recorded_export *exported) { free(exported); }

void hslabs_recorded_export_info(const hslabs_recorded_export *exported, int *star, int *save_data_size) {
    *star = exported->star;
    *save_data_size = exported->star ? 3 : 0;
}

const uint8_t *hslabs_recorded_export_save_data(const hslabs_recorded_export *exported) {
    return exported->star ? fake_save_data : NULL;
}

const char *hslabs_recorded_export_json(const hslabs_recorded_export *exported) {
    return exported->star ? "{\n  \"star\": 1\n}" : "{\n  \"player\": 1\n}";
}

hslabs_result hslabs_read_recorded_message(const uint8_t *bytes, int size, hslabs_recorded_message *out) {
    if (!out) return HSLABS_FAILED;
    memset(out, 0, sizeof *out);
    if (size < 2) {
        out->type = -1;
        return HSLABS_OK;
    }
    out->kind = bytes[0];
    out->type = bytes[0] | bytes[1] << 8;
    strcpy(out->name, "LogicMessageFake");
    out->star = bytes[1];
    out->subtick = size > 2 ? bytes[2] : 0;
    out->checksum = size > 3 ? bytes[3] : 0;
    out->orders = size - 2;
    out->fast_forward_seconds = 7;
    return HSLABS_OK;
}

struct hslabs_rebuilt_star {
    int64_t id;
    int subtick;
    int recorded_fast_forward; /* loaded recording its fast-forward */
    int replaying;             /* a replay begun: 1 + the frames sampled */
    int replay_notes;          /* the orders and losses noted */
    int orders[16];
    int order_count;
    int due[16];
    int due_count;
};

hslabs_result hslabs_load_rebuilt_star(const uint8_t *bytes, int size, hslabs_rebuilt_star **star) {
    *star = NULL;
    if (size < 2 || bytes[0] != HSLABS_RECORDED_STAR_DATA) return HSLABS_REFUSED;
    *star = calloc(1, sizeof **star);
    (*star)->id = bytes[1];
    (*star)->subtick = 10;
    return HSLABS_OK;
}

hslabs_result hslabs_load_rebuilt_star_recording_fast_forward(const uint8_t *bytes, int size,
                                                              hslabs_rebuilt_star **star) {
    hslabs_result r = hslabs_load_rebuilt_star(bytes, size, star);
    if (r == HSLABS_OK) (*star)->recorded_fast_forward = 1;
    return r;
}

hslabs_result hslabs_rebuilt_star_fast_forward(const hslabs_rebuilt_star *star, hslabs_fast_forward **fast_forward) {
    *fast_forward = NULL;
    if (!star || !star->recorded_fast_forward) return HSLABS_NOT_FOUND;
    *fast_forward = &the_rebuilt_fast_forward;
    return HSLABS_OK;
}

void hslabs_rebuilt_star_record_replay(hslabs_rebuilt_star *star, int64_t local_player, int has_our_corporation,
                                       int64_t our_corporation) {
    record("rebuilt_star_record_replay");
    arg(local_player);
    arg(has_our_corporation);
    arg(our_corporation);
    star->replaying = 1;
    star->replay_notes = 0;
}

void hslabs_rebuilt_star_sample_replay(hslabs_rebuilt_star *star) {
    if (star->replaying) star->replaying++;
}

void hslabs_rebuilt_star_note_replay_order(hslabs_rebuilt_star *star, const char *class_name, int64_t player, int ship,
                                           const char *module, int ran) {
    record("rebuilt_star_note_replay_order");
    snprintf(last.text, sizeof last.text, "%s %s", class_name ? class_name : "", module ? module : "");
    arg(player);
    arg(ship);
    arg(ran);
    if (star->replaying) star->replay_notes++;
}

void hslabs_rebuilt_star_note_replay_loss(hslabs_rebuilt_star *star, int ship, int64_t last_damaged_by,
                                          const char *how) {
    record("rebuilt_star_note_replay_loss");
    arg(ship);
    arg(last_damaged_by);
    snprintf(last.text, sizeof last.text, "%s", how ? how : "");
    if (star->replaying) star->replay_notes++;
}

/* The replay ended: the star, and as its clock the frames sampled plus the notes as tenths. */
hslabs_result hslabs_rebuilt_star_end_replay(hslabs_rebuilt_star *star, hslabs_replay **replay) {
    *replay = NULL;
    if (!star->replaying) return HSLABS_NOT_FOUND;
    *replay = malloc(sizeof **replay);
    if (!*replay) return HSLABS_FAILED;
    (*replay)->star = star->id;
    (*replay)->clock = (star->replaying - 1) + star->replay_notes / 10.0;
    star->replaying = 0;
    return HSLABS_OK;
}

void hslabs_free_rebuilt_star(hslabs_rebuilt_star *star) { free(star); }
int64_t hslabs_rebuilt_star_id(const hslabs_rebuilt_star *star) { return star->id; }
int hslabs_rebuilt_star_subtick(const hslabs_rebuilt_star *star) { return star->subtick; }
int hslabs_rebuilt_star_checksum(const hslabs_rebuilt_star *star) { return star->subtick * 100; }
int hslabs_ticks_per_second(void) { return 10; }

int hslabs_rebuilt_star_schedule(hslabs_rebuilt_star *star, const uint8_t *bytes, int size, int *last_subtick) {
    if (size < 2 || bytes[0] != HSLABS_RECORDED_SCHEDULED_ORDERS) return -1;
    int scheduled = 0;
    *last_subtick = star->subtick;
    for (int i = 2; i < size && star->order_count < 16; i++) {
        if (bytes[i] <= star->subtick) continue;
        star->orders[star->order_count++] = bytes[i];
        if (bytes[i] > *last_subtick) *last_subtick = bytes[i];
        scheduled++;
    }
    return scheduled;
}

int hslabs_rebuilt_star_schedule_held(hslabs_rebuilt_star *star, const uint8_t *bytes, int size, int *last_subtick) {
    if (size < 2 || bytes[0] != HSLABS_RECORDED_HELD_ORDERS) return -1;
    *last_subtick = star->subtick + 50;
    return 3;
}

int hslabs_rebuilt_star_due(hslabs_rebuilt_star *star) {
    star->due_count = 0;
    for (int i = 0; i < star->order_count; i++) {
        if (star->orders[i] == star->subtick + 1) star->due[star->due_count++] = star->orders[i];
    }
    return star->due_count;
}

int hslabs_rebuilt_star_due_order(const hslabs_rebuilt_star *star, int index, hslabs_rebuilt_order *out) {
    if (index < 0 || index >= star->due_count) return -1;
    memset(out, 0, sizeof *out);
    out->subtick = star->due[index];
    strcpy(out->class_name, "LogicCommandActivateModule");
    out->player = 77;
    out->ship = star->due[index] == 12 ? -1 : 3;
    strcpy(out->module, star->due[index] == 12 ? "" : "Laser");
    out->runs = star->due[index] != 12;
    return 0;
}

hslabs_result hslabs_rebuilt_star_tick(hslabs_rebuilt_star *star) {
    star->subtick++;
    return HSLABS_OK;
}

int hslabs_rebuilt_star_ships(hslabs_rebuilt_star *star) { return star ? 1 : 0; }

int hslabs_rebuilt_star_ship(const hslabs_rebuilt_star *star, int index, hslabs_rebuilt_ship *out) {
    if (!star || index != 0) return -1;
    memset(out, 0, sizeof *out);
    out->id = 3;
    out->owner = 77;
    strcpy(out->type, "Battleship");
    out->level = 6;
    out->hp = 900;
    out->max_hp = 1000;
    out->last_damaged_by = 78;
    out->jumping = 1;
    out->drone_lifetime_ticks = 4;
    return 0;
}

void hslabs_rebuilt_star_player_name(const hslabs_rebuilt_star *star, int64_t player, char *name, int capacity) {
    (void)star;
    snprintf(name, capacity, "player %lld", (long long)player);
}

hslabs_result hslabs_rebuilt_star_player_corporation(const hslabs_rebuilt_star *star, int64_t player,
                                                    int64_t *corporation) {
    *corporation = 0;
    if (!star) return HSLABS_FAILED;
    if (player == 0) return HSLABS_NOT_FOUND;
    *corporation = player + 100;
    return HSLABS_OK;
}

/* Departures: while recorded, one waits to be taken. */
static int rebuilt_departure_waiting;

void hslabs_rebuilt_star_record_departures(hslabs_rebuilt_star *star, int on) {
    (void)star;
    record("rebuilt_star_record_departures");
    arg(on);
    rebuilt_departure_waiting = on;
}

hslabs_result hslabs_rebuilt_star_take_departures(hslabs_rebuilt_star *star, hslabs_departure *departures,
                                                  int capacity, int *count) {
    *count = 0;
    if (!star) return HSLABS_FAILED;
    if (rebuilt_departure_waiting && capacity > 0) {
        memset(&departures[0], 0, sizeof departures[0]);
        departures[0].ship = 9601;
        departures[0].owner = 9602;
        snprintf(departures[0].type, sizeof departures[0].type, "%s", "Battleship");
        departures[0].level = 5;
        departures[0].how = HSLABS_LEFT_JUMPED_AWAY;
        *count = 1;
        rebuilt_departure_waiting = 0;
    }
    return HSLABS_OK;
}

hslabs_result hslabs_read_recorded_held_orders(const uint8_t *bytes, int size, hslabs_held_order *orders,
                                               int capacity, int *count) {
    *count = 0;
    if (!bytes || size < 2 || bytes[0] != HSLABS_RECORDED_HELD_ORDERS) return HSLABS_REFUSED;
    *count = 1;
    if (orders && capacity > 0) {
        memset(&orders[0], 0, sizeof orders[0]);
        orders[0].subtick = 9701;
        orders[0].player = 9702;
        snprintf(orders[0].command, sizeof orders[0].command, "%s", "SetStaticObjectWaypoint");
        orders[0].target = 9703;
    }
    return HSLABS_OK;
}

hslabs_result hslabs_rebuilt_star_read(const hslabs_rebuilt_star *star, hslabs_star_view **view) {
    *view = star ? &the_star : NULL;
    return star ? HSLABS_OK : HSLABS_FAILED;
}

/* ---- Local simulation (hslabs_sim.h) ---- */

static hslabs_client *const the_forecast = (hslabs_client *)&forecast_clients;

hslabs_result hslabs_sim_open_forecast(hslabs_client *client, hslabs_client **forecast) {
    record("sim_open_forecast");
    hslabs_result result = answer(0, NULL);
    if (!client) return HSLABS_NO_STAR;
    if (result != HSLABS_OK) return result;
    forecast_clients++;
    *forecast = the_forecast;
    return HSLABS_OK;
}

int hslabs_sim_is_forecast(hslabs_client *client) { return client == the_forecast ? 1 : 0; }

/* As the library, refuses a client that is not a forecast. */
static hslabs_result on_forecast(hslabs_client *forecast, hslabs_outcome *outcome) {
    if (forecast == the_forecast) return answer(0, outcome);
    if (outcome) memset(outcome, 0, sizeof *outcome);
    return HSLABS_REFUSED;
}

hslabs_result hslabs_sim_tick(hslabs_client *forecast, int ticks, int (*step)(void *context, int ticks),
                              void *context, hslabs_outcome *outcome) {
    record("sim_tick");
    arg((long long)ticks);
    if (forecast != the_forecast) return on_forecast(forecast, outcome);
    int played = 0;
    while (played < ticks) {
        played++;
        if (step && !step(context, played)) break;
    }
    arg((long long)played);
    return answer(0, outcome);
}

hslabs_result hslabs_sim_play_time_away(hslabs_client *forecast, int seconds, hslabs_outcome *outcome) {
    record("sim_play_time_away");
    arg((long long)seconds);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_roll_counter(hslabs_client *forecast, int rolls, hslabs_outcome *outcome) {
    record("sim_roll_counter");
    arg((long long)rolls);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_reveal_sector(hslabs_client *forecast, int scanner, int q, int r, hslabs_outcome *outcome) {
    record("sim_reveal_sector");
    arg((long long)scanner);
    arg((long long)q);
    arg((long long)r);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_set_credits(hslabs_client *forecast, int credits, hslabs_outcome *outcome) {
    record("sim_set_credits");
    arg((long long)credits);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_add_credits(hslabs_client *forecast, int credits, hslabs_outcome *outcome) {
    record("sim_add_credits");
    arg((long long)credits);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_place_building(hslabs_client *forecast, const char *type, int x, int y, int *building,
                                        hslabs_outcome *outcome) {
    record("sim_place_building");
    snprintf(last.text, sizeof last.text, "%s", type ? type : "");
    arg((long long)x);
    arg((long long)y);
    if (building && forecast == the_forecast) *building = 4321;
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_remove_design(hslabs_client *forecast, int design, hslabs_outcome *outcome) {
    record("sim_remove_design");
    arg((long long)design);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_set_shipment_aside(hslabs_client *forecast, int holder, int shipment,
                                             hslabs_outcome *outcome) {
    record("sim_set_shipment_aside");
    arg((long long)holder);
    arg((long long)shipment);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_land_shipment(hslabs_client *forecast, int shipment, int holder, hslabs_outcome *outcome) {
    record("sim_land_shipment");
    arg((long long)shipment);
    arg((long long)holder);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_set_hydrogen(hslabs_client *forecast, int hydrogen, hslabs_outcome *outcome) {
    record("sim_set_hydrogen");
    arg((long long)hydrogen);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_add_shipment(hslabs_client *forecast, int holder, int shipment, int destination, int reward,
                                      hslabs_outcome *outcome) {
    record("sim_add_shipment");
    arg((long long)holder);
    arg((long long)shipment);
    arg((long long)destination);
    arg((long long)reward);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_remove_shipment(hslabs_client *forecast, int holder, int shipment, hslabs_outcome *outcome) {
    record("sim_remove_shipment");
    arg((long long)holder);
    arg((long long)shipment);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_move_shipment(hslabs_client *forecast, int from, int to, int shipment,
                                       hslabs_outcome *outcome) {
    record("sim_move_shipment");
    arg((long long)from);
    arg((long long)to);
    arg((long long)shipment);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_set_shipment_destination(hslabs_client *forecast, int holder, int shipment, int destination,
                                                  hslabs_outcome *outcome) {
    record("sim_set_shipment_destination");
    arg((long long)holder);
    arg((long long)shipment);
    arg((long long)destination);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_set_artifact(hslabs_client *forecast, int holder, int shipment, int level, int slots,
                                      hslabs_outcome *outcome) {
    record("sim_set_artifact");
    arg((long long)holder);
    arg((long long)shipment);
    arg((long long)level);
    arg((long long)slots);
    return on_forecast(forecast, outcome);
}

hslabs_result hslabs_sim_remove_waiting_artifact(hslabs_client *forecast, int station, hslabs_outcome *outcome) {
    record("sim_remove_waiting_artifact");
    arg((long long)station);
    return on_forecast(forecast, outcome);
}

/* ---- Replaying a recording ---- */

hslabs_result hslabs_replay_message(hslabs_client *client, const uint8_t *bytes, int size, hslabs_outcome *outcome) {
    (void)client;
    record("replay_message");
    arg((long long)size);
    for (int i = 0; i < size && i < HSLABS_FAKE_MAX_ARGS - 1; i++) arg((long long)bytes[i]);
    return answer(0, outcome);
}


hslabs_result hslabs_take_departures(hslabs_client *client, hslabs_departure *departures, int capacity, int *count) {
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    if (fights_on == 1 && departures_left == 0) departures_left = 3;
    while (departures_left > 0 && *count < capacity) {
        hslabs_departure *d = &departures[(*count)++];
        memset(d, 0, sizeof *d);
        d->ship = 9000 + departures_left;
        d->owner = 9101;
        snprintf(d->type, sizeof d->type, "ChainRayDrone");
        d->level = 9102;
        d->drone = 1;
        d->last_damager = 9103;
        d->how = departures_left == 3 ? HSLABS_LEFT_EXPIRED : HSLABS_LEFT_JUMPED_AWAY;
        departures_left--;
    }
    fights_on = fights_on ? 2 : 0; /* given once per recording */
    return HSLABS_OK;
}

hslabs_result hslabs_read_ship_states(hslabs_client *client, hslabs_rebuilt_ship *ships, int capacity, int *count) {
    *count = 0;
    if (!client) return HSLABS_NO_STAR;
    *count = 1;
    if (capacity >= 1 && ships) {
        hslabs_rebuilt_ship *s = &ships[0];
        memset(s, 0, sizeof *s);
        s->id = 9201;
        s->owner = 9202;
        snprintf(s->type, sizeof s->type, "Battleship");
        s->level = 9203;
        s->hp = 9204;
        s->max_hp = 9205;
        s->last_damaged_by = 9206;
        s->jumping = 1;
        s->destroyed_pending_jump = 1;
        s->drone = 1;
        s->drone_lifetime_ticks = 9207;
    }
    return HSLABS_OK;
}

hslabs_result hslabs_read_player_corporation(hslabs_client *client, int64_t player, int64_t *corporation) {
    *corporation = 0;
    if (!client) return HSLABS_NO_STAR;
    record("read_player_corporation");
    arg((long long)player);
    if (player <= 0) return HSLABS_NOT_FOUND;
    *corporation = 9301;
    return HSLABS_OK;
}

struct hslabs_chat_view {
    int unused;
};
static struct hslabs_chat_view the_chat;

hslabs_result hslabs_read_chat(hslabs_client *client, hslabs_chat_page page, hslabs_chat_view **chat) {
    record("read_chat");
    arg(page);
    *chat = NULL;
    if (!client) return HSLABS_NO_STAR;
    if (next_result != HSLABS_PLANNED) return next_result;
    *chat = &the_chat;
    return HSLABS_OK;
}

void hslabs_free_chat(hslabs_chat_view *chat) { (void)chat; }

int hslabs_chat_count(const hslabs_chat_view *chat) { return chat ? 2 : 0; }

int hslabs_chat_line_at(const hslabs_chat_view *chat, int index, hslabs_chat_line *out) {
    (void)chat;
    if (index < 0 || index > 1) return -1;
    memset(out, 0, sizeof *out);
    out->id = 6101 + index;
    snprintf(out->type, sizeof out->type, "%s", index == 0 ? "ChatLine" : "AllianceJoin");
    if (index == 0) {
        out->has_sender = 1;
        out->sender.id = 6103;
        snprintf(out->sender.name, sizeof out->sender.name, "Player 1");
        out->sender.red_star_level = 7;
    }
    out->sent_milliseconds = 1767225600000LL + index;
    snprintf(out->text, sizeof out->text, "%s", index == 0 ? "hello" : "");
    out->channel = 2;
    out->int_param = index == 0 ? -1 : 6104;
    out->long_param = -1;
    snprintf(out->string_param, sizeof out->string_param, "%s", index == 0 ? "" : "param");
    return 0;
}

hslabs_result hslabs_send_chat(hslabs_client *client, hslabs_chat_page page, const char *text, int send,
                               hslabs_outcome *outcome) {
    (void)client;
    record("send_chat");
    snprintf(last.text, sizeof last.text, "%s", text ? text : "");
    arg(page);
    return answer(send, outcome);
}
