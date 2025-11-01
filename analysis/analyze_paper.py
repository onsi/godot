import numpy as np
import experiments_loader
import matplotlib.pyplot as plt
import matplotlib.gridspec as gridspec
import theory_loader
import math
import sys
import hiss
import matplotlib.lines as mlines
import os

plt.ioff()
plt.rcParams.update({
    "xtick.direction": "in",
    "ytick.direction": "in",
    "xtick.top": True,
    "ytick.right": True,
    "mathtext.fontset": "dejavuserif"
})

theory = theory_loader.TheoryResults.load("theory_results")

# The names of the various result files are odd (e.g. sev-II-A) because they correspond to sections in my original
# research notes.  Not secitons in the paper.

def main():
    os.makedirs("./paper/png", exist_ok=True)
    hiss.clear_scroll_back()
    current_module = sys.modules[__name__]
    methods = dir(current_module)
    has_focus = False
    methods_to_run = []
    for method in methods:
        if method.startswith("Ffig"):
            has_focus = True
            methods_to_run.append(method)
        if method.startswith("fig"):
            methods_to_run.append(method)

    if has_focus:
        hiss.pln("{{bold}}{{red}}Focus mode{{/}} - only running methods starting with F{{/}}")
        methods_to_run = [m for m in methods_to_run if m.startswith("F")]
    
    for method in methods_to_run:            
        hiss.pln("{{bold}}Running %s{{/}}", method)
        getattr(current_module, method)()
    hiss.pln("Plots are in ./paper")

def delta_sim_theory(experiment, theory):
    quartiles = theory.cumulative_y
    Tw_theory = theory.cumulative_x
    Tw_sim = np.quantile(experiment.moran_winning_generation, quartiles)
    trufa = Tw_theory < experiment.max_generations
    return (Tw_theory[trufa] - Tw_sim[trufa])/Tw_sim[trufa], quartiles[trufa]

def delta_sim_sim(experiment, comp_experiment):
    quartiles = np.arange(0.05,1.0,0.05)
    Tw_sim = np.quantile(experiment.moran_winning_generation, quartiles)
    Tw_comp = np.quantile(comp_experiment.moran_winning_generation, quartiles)
    trufa = (Tw_comp < experiment.max_generations) & (Tw_sim < experiment.max_generations)
    return (Tw_comp[trufa] - Tw_sim[trufa])/Tw_sim[trufa], quartiles[trufa]

def chisq_sim_theory(experiment, theory, verbose=False):
    theory_bins = [theory.quartiles[0]]
    theory_hist = [0.05]
    i = 1
    while i < len(theory.quartiles):
        theory_hist[-1] += 0.05
        if theory.quartiles[i] > theory.quartiles[i-1] and theory.quartiles[i] < experiment.max_generations:
            theory_bins.append(theory.quartiles[i])
            theory_hist.append(0)
        i += 1

    # add the last bin (essentially, go up to infinite waiting times)
    theory_bins.append(1e30)
    if theory.quartiles[len(theory.quartiles) - 1] < experiment.max_generations:
        theory_hist[-1] = 0.05
    else:
        theory_hist[-1] += 0.05

    theory_hist = experiment.num_populations * np.array(theory_hist)
    theory_bins = np.array(theory_bins)
    sim_hist, _ = np.histogram(experiment.winning_generation_with_max, bins=theory_bins)

    trufa = (theory_hist) > 0
    ch = np.sum((sim_hist[trufa] - theory_hist[trufa])*(sim_hist[trufa] - theory_hist[trufa]) / (theory_hist[trufa])) / (sum(trufa) - 1)

    if verbose:
        hiss.plni(1, "{{blue}}%s{{/}} vs {{red}}%s{{/}}", experiment, theory)
        hiss.plni(2, "{{red}}Theory Bins{{/}} %s",  theory_bins)
        hiss.plni(2, "{{red}}Theory Hist{{/}} %s", theory_hist)
        hiss.plni(2, "{{blue}}Sim Hist{{/}} %s", sim_hist)
        hiss.plni(2, "{{green}}χ²{{/}} {{bold}}%s{{/}}{{/}}", ch)

    return ch, r"\chi^2_\nu=" + f"{ch:.2f}"

def chisq_xiE_sim_sim(experiment, comp_experiment, verbose=False):
    if not np.all(np.equal(experiment.generation_bins, comp_experiment.generation_bins)):
        raise Exception("Cannot perform chisq_xiE_sim_sim because generation bins are not the same")
    if experiment.max_generations != comp_experiment.max_generations:
        raise Exception("Cannot perform chisq_xiE_sim_sim because max_generations are not the same")
    if experiment.num_populations != comp_experiment.num_populations:
        raise Exception("Cannot perform chisq_xiE_sim_sim because num_populations are not the same")
    trufa = comp_experiment.binned_winning_generation > 0
    sim_hist = experiment.binned_winning_generation[trufa]
    comp_hist = comp_experiment.binned_winning_generation[trufa]
    ch = np.sum((sim_hist - comp_hist)*(sim_hist - comp_hist) / (comp_hist))  / (sum(trufa) - 1)
    xiE = (comp_experiment.expected_waiting_time - experiment.expected_waiting_time) / experiment.expected_waiting_time

    if verbose:
        hiss.plni(1, "{{blue}}%s{{/}} vs {{red}}%s{{/}}", experiment, comp_experiment)
        hiss.plni(2, "{{red}}Comp Hist{{/}} %s", comp_hist)
        hiss.plni(2, "{{blue}}Sim Hist{{/}} %s", sim_hist)
        hiss.plni(2, "{{red}}Comp E{{/}} {{bold}}%s{{/}}", comp_experiment.expected_waiting_time)
        hiss.plni(2, "{{blue}}Sim E{{/}} {{bold}}%s{{/}}", experiment.expected_waiting_time)
        hiss.plni(2, "{{green}}χ²{{/}} {{bold}}%s{{/}}{{/}}; {{yellow}}xi(E){{/}} {{bold}}%s{{/}}", ch, xiE)

    return ch, xiE

def save(fig, filename):
    fig.savefig(f"./paper/png/{filename}.png")
    fig.savefig(f"./paper/{filename}.pdf")
    hiss.show_image(f"./paper/png/{filename}.png", height=40)
    hiss.plni(1, "📈 {{bold}}./paper/%s.pdf{{/}}", filename)

def fig_neutral_m1_w6():
    suite = experiments_loader.Suite.load("sec-II-A").with_m(1).with_W(6)
    suite = suite.with_method_delta_stochastic().with_disallow_back_mutations(False).with_num_populations(10000)

    experiment = suite.experiment

    fig = plt.figure(layout="tight", figsize = [4+1, 4], dpi=200)
    gs = gridspec.GridSpec(1, 2, figure=fig, width_ratios=[4,1], wspace=0)
    ax_dist = fig.add_subplot(gs[0,0])
    ax_delta = fig.add_subplot(gs[0,1], sharey=ax_dist)
    ax_delta.tick_params(labelleft=False)

    ax_dist.plot(experiment.cumulative_x, experiment.cumulative_winning_generation, lw=1, color="black", label="Godot")

    theory_c2 = theory.with_section_tag("5a1").with_m(1).result
    _, ch = chisq_sim_theory(experiment, theory_c2)
    ax_dist.plot(theory_c2.cumulative_x, theory_c2.cumulative_y, lw=1, color="red", label=r"$\bar{C}=2,"+ch+"$")

    theory_hit = theory.with_section_tag("1a").result
    _, ch = chisq_sim_theory(experiment, theory_hit)
    ax_dist.plot(theory_hit.cumulative_x, theory_hit.cumulative_y, lw=1, color="blue", label=r"Refined & hit variables$,"+ch+"$")
    
    ax_dist.set_xlim(1e5, 5e9)
    ax_dist.set_ylim(-0.05,1.05)
    ax_dist.set_xscale("log")
    ax_dist.set_xlabel(r"$T_m$ (Generations)")
    ax_dist.set_ylabel("$F_{T_m}$")
    ax_dist.legend(loc="lower left", fontsize="small", frameon=False)

    d, quartiles = delta_sim_theory(experiment, theory_c2)
    ax_delta.plot(d, quartiles, lw=1, color="red")

    d, quartiles = delta_sim_theory(experiment, theory_hit)
    ax_delta.plot(d, quartiles, lw=1, color="blue")

    ax_delta.axvline(0, ls=":", lw=1, color="black")
    ax_delta.set_xlabel(r"$\xi$")
    ax_delta.set_xlim(-0.3,0.3)
    ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])

    hiss.pln("<Tw|sim>: %.4e ± %.4e", experiment.expected_waiting_time, experiment.std_waiting_time)
    hiss.pln("<Tw|C=2>: %.4e", theory_c2.expected_waiting_time)
    hiss.pln("<Tw|C=3>: %.4e", theory_hit.expected_waiting_time)

    save(fig, "fig_neutral_m1_w6")

def fig_m1_w6_multi_ds():
    dss = [0,1e-6,1e-5,1e-4,1e-3,1e-2,1e-1,1e0]
    dss_plot = [1e-7, 1e-6, 1e-5, 1e-4, 1e-3, 1e-2, 1e-1, 1e0] #make log-scale friendly
    dss_colors = {0: "#a00", 1e-6: "red", 1e-5: "orange", 1e-4: "#d4b132", 1e-3: "green", 1e-2: "blue", 1e-1: "purple", 1e0: "black"}
    ds_labels = {0:"Neutral", 1e-6: r"$\Delta s = 10^{-6}$", 1e-5: r"$\Delta s = 10^{-5}$", 1e-4: r"$\Delta s = 10^{-4}$", 1e-3: r"$\Delta s = 10^{-3}$", 1e-2: r"$\Delta s = 10^{-2}$", 1e-1: r"$\Delta s = 10^{-1}$", 1e0: r"$\Delta s = 1$"}
    ds_name = {1e-6: "1e-6", 1e-5: "1e-5", 1e-4: "1e-4", 1e-3: "1e-3", 1e-2: "1e-2", 1e-1: "1e-1", 1e0: "1e0"}

    experiments = {}
    experiments[0] = experiments_loader.Suite.load("sec-II-A").with_m(1).with_W(6).with_method_delta_stochastic().with_disallow_back_mutations(False).with_num_populations(10000).experiment
    suite = experiments_loader.Suite.load("sec-II-B").with_m(1).with_W(6).with_method_delta_stochastic().with_disallow_back_mutations(False).with_num_populations(10000)
    for ds in dss[1:]:
        name = "II-B - %s - ∆S" % ds_name[ds]
        experiments[ds] = suite.with_name(name).experiment

    all_hit = theory.with_m(1).with_W(6).with_hit_variables()
    all_c2 = theory.with_m(1).with_W(6).with_distance_classes(2).with_disallow_back_mutations(False).with_require_fixed_order(False).with_fitness_type_mult()

    theory_c2 = {}
    theory_hit = {}
    for ds in dss:
        if all_c2.with_fitness_parameter(1+ds).has_result():
            theory_c2[ds] = all_c2.with_fitness_parameter(1+ds).result
        else:
            theory_c2[ds] = None
        theory_hit[ds] = all_hit.with_fitness_parameter(1+ds).result

    fig = plt.figure(layout="tight", figsize = [4+4+1,4], dpi= 200)
    gs_outer = gridspec.GridSpec(1, 3, figure=fig, width_ratios=[4,0.2, 5],wspace=0)
    gs_left = gridspec.GridSpecFromSubplotSpec(2, 1, subplot_spec=gs_outer[0, 0], hspace=0, height_ratios=[3,2])
    ax_mean_tm = fig.add_subplot(gs_left[0, 0])
    ax_chisq = fig.add_subplot(gs_left[1, 0], sharex=ax_mean_tm)

    gs_right = gridspec.GridSpecFromSubplotSpec(1, 2, subplot_spec=gs_outer[0, 2], wspace=0, width_ratios=[4,1])
    ax_dist = fig.add_subplot(gs_right[0,0])
    ax_delta = fig.add_subplot(gs_right[0,1], sharey=ax_dist)


    c2_chisq = []
    c2_chisq_ds = []
    hit_chisq = []
    hit_chisq_ds = []

    # Tw distributions
    for i in range(len(dss)):
        ds = dss[len(dss)-1-i] 
        ax_dist.plot(experiments[ds].cumulative_x, experiments[ds].cumulative_winning_generation, lw=1, label=ds_labels[ds], color=dss_colors[ds])
        if theory_c2[ds] != None:
            ax_dist.plot(theory_c2[ds].cumulative_x, theory_c2[ds].cumulative_y, lw=1, ls=":", color=dss_colors[ds])
            d, quartiles = delta_sim_theory(experiments[ds], theory_c2[ds])
            ax_delta.plot(d, quartiles, lw=1, color=dss_colors[ds], ls=":")
            chisq, _ = chisq_sim_theory(experiments[ds], theory_c2[ds])
            c2_chisq.append(chisq)
            c2_chisq_ds.append(dss_plot[len(dss)-1-i])

        ax_dist.plot(theory_hit[ds].cumulative_x, theory_hit[ds].cumulative_y, lw=2, ls="--",  color=dss_colors[ds])
        d, quartiles = delta_sim_theory(experiments[ds], theory_hit[ds])
        ax_delta.plot(d, quartiles, lw=1, color=dss_colors[ds], ls="--")
        chisq, _ = chisq_sim_theory(experiments[ds], theory_hit[ds])
        hit_chisq.append(chisq)
        hit_chisq_ds.append(dss_plot[len(dss)-1-i])

    additional_legend = ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, label='Godot'),
        mlines.Line2D([], [], color='black', lw=1, ls=":",label=r"$\bar{C}=2$"),
        mlines.Line2D([], [], color='black', lw=2, ls="--", label=r"Refined"),
    ], loc="upper left", fontsize="small", frameon=False)
    ax_dist.add_artist(additional_legend)

    ax_dist.tick_params(labelleft=False)
    ax_dist.set_xlim(1e2, 5e9)
    ax_dist.set_ylim(-0.05,1.05)
    ax_dist.set_xscale("log")
    ax_dist.set_xlabel(r"$T_m$ (Generations)")
    ax_dist.legend(loc="lower left", fontsize="small", frameon=False, ncols=3)

    ax_delta.tick_params(labelleft=False, labelright=True)
    ax_delta.axvline(0, ls=":", lw=1, color="black")
    ax_delta.set_xlabel(r"$\xi$")
    ax_delta.set_ylabel("$F_{T_m}$")
    ax_delta.yaxis.set_label_position("right")
    ax_delta.set_xlim(-0.3,0.3)
    ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])

    # Mean waiting times
    ds_tick_labels = ["Neutral", "$10^{-6}$", "$10^{-5}$", "$10^{-4}$", "$10^{-3}$", "$10^{-2}$", "$10^{-1}$", "$1$"]
    ax_mean_tm.plot(dss_plot, [experiments[ds].expected_waiting_time for ds in dss], lw=1, color="black", label="Godot", marker="o", markerfacecolor='white')
    ax_mean_tm.plot(dss_plot, [(None if theory_c2[ds] == None else theory_c2[ds].expected_waiting_time)  for ds in dss], lw=1, color="red", label=r"$\bar{C}=2$", marker="+")
    ax_mean_tm.plot(dss_plot, [theory_hit[ds].expected_waiting_time for ds in dss], lw=1, color="blue", label=r"Refined & hit variables", marker="+")

    ax_mean_tm.tick_params(labelbottom=False)
    ax_mean_tm.set_xscale("log")
    ax_mean_tm.set_yscale("log")
    ax_mean_tm.set_ylabel(r"$E(T_m)$")
    ax_mean_tm.legend(loc="lower left", fontsize="small", frameon=False)

    # chisq 
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.plot(c2_chisq_ds, c2_chisq, lw=1, color="red", marker="+")
    ax_chisq.plot(hit_chisq_ds, hit_chisq, lw=1, color="blue", marker="+")
    ax_chisq.set_yscale("log")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_xlabel(r"$\Delta s$")
    ax_chisq.set_xticks(dss_plot, labels=ds_tick_labels, fontsize=8)
    
    save(fig, "fig_m1_w6_multi_ds")

def fig_m1_multi_w_multi_ds():
    dss = [0,1e-6,1e-5,1e-4,1e-3,1e-2,1e-1,1e0]
    ws = [6,7,8,9]
    dss_colors = {0: "#a00", 1e-6: "red", 1e-5: "orange", 1e-4: "#d4b132", 1e-3: "green", 1e-2: "blue", 1e-1: "purple", 1e0: "black"}
    ds_labels = {0:"Neutral", 1e-6: r"$\Delta s = 10^{-6}$", 1e-5: r"$\Delta s = 10^{-5}$", 1e-4: r"$\Delta s = 10^{-4}$", 1e-3: r"$\Delta s = 10^{-3}$", 1e-2: r"$\Delta s = 10^{-2}$", 1e-1: r"$\Delta s = 10^{-1}$", 1e0: r"$\Delta s = 1$"}
    ds_tick_labels = ["Neutral", "$10^{-6}$", "$10^{-5}$", "$10^{-4}$", "$10^{-3}$", "$10^{-2}$", "$10^{-1}$", "$1$"]
    dss_plot = [1e-7, 1e-6, 1e-5, 1e-4, 1e-3, 1e-2, 1e-1, 1e0] #make log-scale friendly
    w_colors = {6: "black", 7: "blue", 8: "green", 9: "red"}

    suite = experiments_loader.Suite.load("sec-II-C").with_m(1).with_method_delta_stochastic().with_disallow_back_mutations(False)

    experiments = {}
    theory_hit = {}

    for w in ws:
        experiments[w] = {}
        theory_hit[w] = {}
        for ds in dss:
            base_fitness = math.ceil(1/ds) if ds > 0 else 1
            fitness_gain = 1 if ds > 0 else 0
            experiments[w][ds] = suite.with_W(w).with_base_fitness_level(base_fitness).with_fitness_gain_per_regulatory_region(fitness_gain).experiment
            theory_hit[w][ds] = theory.with_m(1).with_W(w).with_hit_variables().with_fitness_parameter(1+ds).result

    fig = plt.figure(layout="tight", figsize = [(4+1)*2,4*2], dpi= 200)
    gs = gridspec.GridSpec(2, 2, figure=fig, wspace=0, hspace=0)
    sgs = {}
    sgs[7] = gridspec.GridSpecFromSubplotSpec(1, 2, subplot_spec=gs[0, 0], wspace=0, width_ratios=[4,1])
    sgs[8] = gridspec.GridSpecFromSubplotSpec(1, 2, subplot_spec=gs[0, 1], wspace=0, width_ratios=[4,1])
    sgs[9] = gridspec.GridSpecFromSubplotSpec(1, 2, subplot_spec=gs[1, 1], wspace=0, width_ratios=[4,1])


    sgs["chisq"] = gridspec.GridSpecFromSubplotSpec(3, 2, subplot_spec=gs[1, 0], hspace=0, wspace=0, height_ratios=[0.2,3,2], width_ratios=[5,0.1586])

    ax_dist = {}
    ax_delta = {}
    i = 0
    sharey = None
    for w in ws[1:]:
        ax_dist[w] = fig.add_subplot(sgs[w][0, 0], sharey = sharey)
        if sharey == None:
            sharey = ax_dist[w]
        ax_delta[w] = fig.add_subplot(sgs[w][0, 1], sharey = sharey)
        ax_delta[w].tick_params(labelleft=False)
        i += 2
    
    for w in ws[1:]:
        for ds in dss[::-1]:
            ax_dist[w].plot(experiments[w][ds].cumulative_x, experiments[w][ds].cumulative_winning_generation, lw=1, label=ds_labels[ds], color=dss_colors[ds])
            ax_dist[w].plot(theory_hit[w][ds].cumulative_x, theory_hit[w][ds].cumulative_y, lw=2, ls="--",  color=dss_colors[ds])

            d, quartiles = delta_sim_theory(experiments[w][ds], theory_hit[w][ds])
            ax_delta[w].plot(d, quartiles, lw=1, color=dss_colors[ds])

        ax_dist[w].text(0.03, 0.97, f"$W={w}; B={experiments[w][dss[0]].num_populations}$", fontsize=12, horizontalalignment="left", verticalalignment="top", transform=ax_dist[w].transAxes)
        ax_dist[w].set_xlim(5e2, 5e10)
        ax_dist[w].set_xscale("log")
        ax_dist[w].set_xlabel(r"$T_m$ (Generation)")

        ax_delta[w].axvline(0, ls=":", lw=1, color="black")
        ax_delta[w].set_xlabel(r"$\xi$")
        ax_delta[w].set_xlim(-0.3,0.3)
        ax_delta[w].set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])

    ax_dist[7].tick_params(labelbottom=False, labeltop=True)
    ax_dist[7].set_ylabel(r"$F_{T_m}$")
    ax_dist[7].xaxis.set_label_position("top")
    ax_delta[7].tick_params(labelbottom=False, labeltop=True)
    ax_delta[7].xaxis.set_label_position("top")

    ax_dist[8].tick_params(labelleft=False,labelbottom=False, labeltop=True)
    ax_dist[8].xaxis.set_label_position("top")
    ax_delta[8].tick_params(labelbottom=False, labeltop=True, labelright=True)
    ax_delta[8].set_ylabel(r"$F_{T_m}$")
    ax_delta[8].xaxis.set_label_position("top")
    ax_delta[8].yaxis.set_label_position("right")
    
    ax_dist[9].axvline(experiments[9][0].max_generations, lw=2, color="#555", ls=":")
    ax_dist[9].tick_params(labelleft=False)
    ax_delta[9].set_ylabel(r"$F_{T_m}$")
    ax_delta[9].tick_params(labelright=True)
    ax_delta[9].yaxis.set_label_position("right")

    additional_legend = ax_dist[9].legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, label='Godot'),
        mlines.Line2D([], [], color='black', lw=2, ls="--", label=r"Refined"),
    ], loc="upper left", fontsize="small", frameon=False, bbox_to_anchor=(0,0.90))
    ax_dist[9].add_artist(additional_legend)
    ax_dist[9].legend(loc = "upper left", fontsize="small", frameon=False, ncols=2, bbox_to_anchor=(0,0.75))
    

    ax_mean_tm = fig.add_subplot(sgs["chisq"][1,0])
    ax_chisq = fig.add_subplot(sgs["chisq"][2, 0], sharex=ax_mean_tm)
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    for w in ws:
        ax_mean_tm.plot(dss_plot, [experiments[w][ds].expected_waiting_time for ds in dss], lw=1, color=w_colors[w], marker="o", markerfacecolor='white', label=f"$W={w}$")
        ax_mean_tm.plot(dss_plot, [theory_hit[w][ds].expected_waiting_time for ds in dss], lw=2, ls="--", color=w_colors[w], marker="+")
        for ds in dss:
            hiss.plni(1, "W=%d, ∆s=%s, ∆<Tw>/<Tw>= %.2f%%", w, ds, (experiments[w][ds].expected_waiting_time - theory_hit[w][ds].expected_waiting_time)/theory_hit[w][ds].expected_waiting_time*100.0)
        hit_chisq = []
        for ds in dss:
            chisq, _ = chisq_sim_theory(experiments[w][ds], theory_hit[w][ds])
            hit_chisq.append(chisq)
        ax_chisq.plot(dss_plot, hit_chisq, lw=1, color=w_colors[w], marker="+")


    ax_mean_tm.tick_params(labelbottom=False)
    ax_mean_tm.set_xscale("log")
    ax_mean_tm.set_yscale("log")
    ax_mean_tm.set_ylabel(r"$E(T_m)$")
    additional_legend = ax_mean_tm.legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, label='Godot'),
        mlines.Line2D([], [], color='black', lw=2, ls="--", label=r"Refined"),
    ], loc="lower left", fontsize="small", frameon=False, bbox_to_anchor=(0.25,0))
    ax_mean_tm.add_artist(additional_legend)
    ax_mean_tm.legend(loc="lower left", fontsize="small", frameon=False)

    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_xlabel(r"$\Delta s$")
    ax_chisq.set_xticks(dss_plot, labels=ds_tick_labels, fontsize=8)

    save(fig, "fig_m1_multi_w_multi_ds")

def fig_search_difficulty():
    fig = plt.figure(layout="tight", figsize=[4+8, 3*2], dpi=200)
    gs_outer = gridspec.GridSpec(1, 3, figure=fig, width_ratios=[4,0.2, 8],wspace=0)
    gs_left = gridspec.GridSpecFromSubplotSpec(2, 1, subplot_spec=gs_outer[0, 0], hspace=0)
    ax_dist = fig.add_subplot(gs_left[0, 0])
    ax_d1_dist = fig.add_subplot(gs_left[1, 0], sharex=ax_dist, sharey=ax_dist)
    ax_hit = fig.add_subplot(gs_outer[0, 2])

    ws = [6,7,8,9]
    w_colors = {6: "black", 7: "blue", 8: "green", 9: "red"}
    ws = [6,7,8,9]
    ds = 1e-1
    ds_labels = {0:"Neutral", 1e-6: r"$\Delta s = 10^{-6}$", 1e-5: r"$\Delta s = 10^{-5}$", 1e-4: r"$\Delta s = 10^{-4}$", 1e-3: r"$\Delta s = 10^{-3}$", 1e-2: r"$\Delta s = 10^{-2}$", 1e-1: r"$\Delta s = 10^{-1}$", 1e0: r"$\Delta s = 1$"}

    suite = experiments_loader.Suite.load("sec-II-C").with_m(1).with_method_delta_stochastic().with_disallow_back_mutations(False)

    experiments = {}
    for w in ws:
        base_fitness = math.ceil(1/ds) if ds > 0 else 1
        fitness_gain = 1 if ds > 0 else 0
        experiments[w] = suite.with_W(w).with_base_fitness_level(base_fitness).with_fitness_gain_per_regulatory_region(fitness_gain).experiment

    for w in ws:
        ax_dist.plot(experiments[w].generation_bin_centers, experiments[w].normalized_binned_winning_generation, label=f"$W={w}$", color=w_colors[w])
        trufa = []
        for starting_distances in experiments[w].starting_distance_distribution:
            # starting_distances[0] tells us about the starting distance distribution for the m = 1 regulatory region
            # starting_distances[0][n] tells us the number of subsequences that had a starting distance n-away
            # starting_distances[0][0:2].sum(), therefore, tells us the number of subsequences that were 0 away (i.e. were matches) or 1 away (i.e. are easy off-by-1 searches)
            num_d_leq_1 = starting_distances[0][0:2].sum()
            trufa.append(num_d_leq_1 == 0 )
        ax_d1_dist.plot(experiments[w].generation_bin_centers, experiments[w].binned_winning_generation_subset(trufa) / experiments[w].num_populations * 100, color=w_colors[w])
        ax_d1_dist.plot(experiments[w].generation_bin_centers, experiments[w].normalized_binned_winning_generation, alpha=0.2, color=w_colors[w])

    ax_d1_dist.legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, alpha=0.2, label='All'),
        mlines.Line2D([], [], color='black', lw=1, label=r"$\delta_\text{min} > 1$"),
    ], loc="upper left", fontsize="small", frameon=False)

    ax_dist.set_xscale("log")
    ax_dist.set_xlim(5e1, 2e9)
    ax_dist.set_ylim(-2,22)
    ax_dist.set_ylabel("% Populations")
    ax_dist.set_xlabel("$T_m$")
    ax_dist.tick_params(labelbottom=False, labeltop=True)
    ax_dist.legend(loc="upper left", fontsize="small", frameon=False)
    ax_dist.xaxis.set_label_position("top")

    ax_d1_dist.set_ylabel("% Populations")
    ax_d1_dist.set_xlabel("$T_m$")

    H_cutoff=6
    H_pad = 1
    H = np.arange(1, H_cutoff+1, 1)
    x = [0] # delta_min > 2
    x_labels=[r"$H\geq1$"]
    for h in H:
        x.append(h+H_pad) # delta_min = 2
        if h == 1:
            x_labels.append(r"$H = 1$")
        elif h == H_cutoff:
            x_labels.append(f"$> {h-1}$")
        else:
            x_labels.append(f"${h}$")
    for h in H:
        x.append(h + H_pad + H_cutoff + H_pad) # delta_min = 1
        if h == 1:
            x_labels.append(r"$H = 1$")
        elif h == H_cutoff:
            x_labels.append(f"$> {h-1}$")
        else:
            x_labels.append(f"${h}$")
    
    ax_hit.axvline(x[0]-H_pad, ls=":", lw=1, color="#555")
    ax_hit.axvline(x[0]+H_pad, ls=":", lw=1, color="#555")
    ax_hit.text(x[0], 1e9, r"$\delta_\mathrm{min} > 2$", horizontalalignment="center", verticalalignment="bottom", fontsize=12)
    ax_hit.axvline(x[len(H)]+H_pad, ls=":", lw=1, color="#555")
    ax_hit.text((x[1] + x[len(H)])/2, 1e9, r"$\delta_\mathrm{min} = 2$", horizontalalignment="center", verticalalignment="bottom", fontsize=12)
    ax_hit.axvline(x[len(H)*2]+H_pad, ls=":", lw=1, color="#555")
    ax_hit.text((x[len(H)+1] + x[len(H)*2])/2, 1e9, r"$\delta_\mathrm{min} = 1$", horizontalalignment="center", verticalalignment="bottom", fontsize=12)


    for w in ws:
        tm = experiments[w].winning_generation_with_max
        trufa = experiments[w].starting_distance_distribution[:,0, 0:3].sum(axis=1) == 0
        if trufa.sum() > 10:
            tm_subset = tm[trufa]
            ax_hit.scatter(x[0:1], [np.quantile(tm_subset,0.1)], color=w_colors[w], marker="v", s=16)
            ax_hit.scatter(x[0:1], [np.quantile(tm_subset,0.5)], color=w_colors[w], marker="o", s=16)
            ax_hit.scatter(x[0:1], [np.quantile(tm_subset,0.9)], color=w_colors[w], marker="^", s=16)


        trufa = experiments[w].starting_distance_distribution[:,0, 0:2].sum(axis=1) == 0
        qt1 = []
        qt5 = []
        qt9 = []
        for h in H:
            if h == H_cutoff:
                h_trufa = experiments[w].starting_distance_distribution[:,0,2] >= h
            else:
                h_trufa = experiments[w].starting_distance_distribution[:,0,2] == h
            f_trufa = trufa & h_trufa
            if np.sum(f_trufa) > 10:
                tm_subset = tm[f_trufa]
                qt1.append(np.quantile(tm_subset,0.1))
                qt5.append(np.quantile(tm_subset,0.5))
                qt9.append(np.quantile(tm_subset,0.9))
            else:
                qt1.append(np.nan)
                qt5.append(np.nan)
                qt9.append(np.nan)

        ax_hit.plot(x[1:len(H)+1], qt1, color=w_colors[w], marker="v", lw=1, ls = ":", ms=4)
        ax_hit.plot(x[1:len(H)+1], qt5, color=w_colors[w], marker="o", lw=1, ms=4)
        ax_hit.plot(x[1:len(H)+1], qt9, color=w_colors[w], marker="^", lw=1, ls=":", ms=4)

        trufa = experiments[w].starting_distance_distribution[:,0, 0:1].sum(axis=1) == 0
        qt1 = []
        qt5 = []
        qt9 = []
        for h in H:
            if h == H_cutoff:
                h_trufa = experiments[w].starting_distance_distribution[:,0,1] >= h
            else:
                h_trufa = experiments[w].starting_distance_distribution[:,0,1] == h
            f_trufa = trufa & h_trufa

            if np.sum(f_trufa) > 10:
                tm_subset = tm[f_trufa]
                qt1.append(np.quantile(tm_subset,0.1))
                qt5.append(np.quantile(tm_subset,0.5))
                qt9.append(np.quantile(tm_subset,0.9))
            else:
                qt1.append(np.nan)
                qt5.append(np.nan)
                qt9.append(np.nan)

        ax_hit.plot(x[len(H)+1:], qt1, color=w_colors[w], marker="v", lw=1, ls = ":", ms=4)
        ax_hit.plot(x[len(H)+1:], qt5, color=w_colors[w], marker="o", lw=1, ms=4)
        ax_hit.plot(x[len(H)+1:], qt9, color=w_colors[w], marker="^", lw=1, ls=":", ms=4)

        trufa_dmin_1 = experiments[w].starting_distance_distribution[:,0, 0:1].sum(axis=1) == 0

    ax_hit.legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, marker="^", label=r'90%-ile $T_m$', ms=4, ls=":"),
        mlines.Line2D([], [], color='black', lw=1, marker="o", label=r'Median $T_m$', ms=4),
        mlines.Line2D([], [], color='black', lw=1, marker="v", label=r'10%-ile $T_m$', ms=4, ls=":"),
    ], loc="lower left", fontsize="small", frameon=False, bbox_to_anchor=(0.15,0.04))

    ax_hit.set_xticks(x)
    ax_hit.set_xlim(-1, x[-1]+1)
    ax_hit.set_xticklabels(x_labels)
    tick_labels = ax_hit.get_xticklabels()
    
    ax_hit.set_xlabel(r"$H(\delta)$")
    ax_hit.set_ylabel("$T_m$")
    ax_hit.set_ylim(1e3, 5e9)
    ax_hit.set_yscale("log")
    ax_hit.tick_params(labelleft=False, labelright=True)
    ax_hit.yaxis.set_label_position("right")

    ax_dist.text(0.92, 0.9, "A", ha="center", va="center", transform=ax_dist.transAxes, fontsize=14, fontweight="bold")
    ax_d1_dist.text(0.92, 0.9, "B", ha="center", va="center", transform=ax_d1_dist.transAxes, fontsize=14, fontweight="bold")
    ax_hit.text(0.95, 0.95, "C", ha="center", va="center", transform=ax_hit.transAxes, fontsize=14, fontweight="bold")

    save(fig, "fig_search_difficulty")

def fig_multi_m_multi_w_neutral():
    suite = experiments_loader.Suite.load("sec-III-A").with_method_delta_stochastic()
    
    ws = [6,7,8]
    ms = [2,3,4]
    G1 = "ɣ1 - OA"
    G0OA = "ɣ0 - OA"
    G0OF = "ɣ0 - OF"
    GOs = [G1, G0OF, G0OA]
    GOsLabel = {G1: r"$\gamma=1$", G0OA: r"$\gamma=0$; Arbitrary Order", G0OF: r"$\gamma=0$; Fixed Order"}
    GOColors = {G1: "black", G0OA: "blue", G0OF: "red"}
    CClasses = [2,3]
    CClassesLs = {2: ":", 3: "--"}

    def disallow_back_mutations(go):
        return go == G0OA or go == G0OF
    def require_fixed_order(go):
        return go == G0OF

    experiments = {}
    theory_results = {}
    for w in ws:
        experiments[w] = {}
        theory_results[w] = {}
        for m in ms:
            experiments[w][m] = {}
            theory_results[w][m] = {}
            if w == 8 and m == 4: 
                continue
            for go in GOs:
                name = f"III-A - {go} - W{w} - m{m} - ∆S"
                experiments[w][m][go] = suite.with_name(name).experiment
                theory_results[w][m][go] = {}
                for c in CClasses:
                    subset = theory.with_m(m).with_W(w).with_fitness_type_mult().with_fitness_parameter(1.0).with_distance_classes(c).with_disallow_back_mutations(disallow_back_mutations(go)).with_require_fixed_order(require_fixed_order(go))
                    if not subset.has_result():
                        print(f"Calculating theory results for W={w}, m={m}, go={go}, c={c}")
                        subset.result # let it panic

                    if subset.with_stochastic_tunneling(False).has_result():
                        theory_results[w][m][go][c] = subset.with_stochastic_tunneling(False).result
                    else:
                        theory_results[w][m][go][c] = subset.results[0] # some of the theory results are incorrectgly labeled wrt stochastic tunneling.  the difference is minor, though, so we ignore this and just pick the first entry

    fig = plt.figure(layout="tight", figsize = [(4+1)*3,4*3], dpi= 200)
    gs = gridspec.GridSpec(3,3,figure=fig,wspace=0,hspace=0)
    gs_bottom_right = gridspec.GridSpecFromSubplotSpec(2, 2, subplot_spec=gs[2,2], height_ratios=[0.05,1], width_ratios=[0.05,1], wspace=0, hspace=0)
    ax = {}
    ax_comparison = fig.add_subplot(gs_bottom_right[1,1])

    ax_comparison.set_ylabel(r"$\chi^2_\nu$")
    ax_comparison.set_xlabel(r"$\xi(E)$")
    ax_comparison.yaxis.set_label_position("right")
    ax_comparison.tick_params(labelleft=False, labelright=True)
    ax_comparison.axhline(1, ls=":", lw=1, color="black")
    ax_comparison.axvline(0, ls=":", lw=1, color="black")


    sharex_dist=None
    sharex_delta=None
    for w in ws:
        wi = ws.index(w)
        ax[w] = {}
        sharey=None
        for m in ms:
            if w == 8 and m == 4: 
                continue
            mi = ms.index(m)
            ax[w][m] = {}
            sgs = gridspec.GridSpecFromSubplotSpec(1,2,subplot_spec=gs[wi, mi], wspace=0, width_ratios=[4,1])
            ax[w][m]["dist"] = fig.add_subplot(sgs[0,0], sharex = sharex_dist, sharey = sharey)
            if sharex_dist == None:
                sharex_dist = ax[w][m]["dist"]
            if sharey == None:
                sharey = ax[w][m]["dist"]
            ax[w][m]["delta"] = fig.add_subplot(sgs[0,1], sharex = sharex_delta, sharey=sharey)
            if sharex_delta == None:
                sharex_delta = ax[w][m]["delta"]
            axdelta = ax[w][m]["delta"]
            axdist = ax[w][m]["dist"]

            axdist.text(0.03, 0.97, f"$W={w}; m={m};B={experiments[w][m][G1].num_populations}$", fontsize=12, horizontalalignment="left", verticalalignment="top", transform=axdist.transAxes)
            for go in GOs:
                axdist.plot(experiments[w][m][go].cumulative_x, experiments[w][m][go].cumulative_winning_generation, lw=1, label=GOsLabel[go], color=GOColors[go])
                for c in CClasses:
                    axdist.plot(theory_results[w][m][go][c].cumulative_x, theory_results[w][m][go][c].cumulative_y, lw=1, ls=CClassesLs[c], color=GOColors[go])
                    d, quartiles = delta_sim_theory(experiments[w][m][go], theory_results[w][m][go][c])
                    axdelta.plot(d, quartiles, lw=1, color=GOColors[go], ls=CClassesLs[c])
                    ch, _ = chisq_sim_theory(experiments[w][m][go], theory_results[w][m][go][c])

                    Esim = experiments[w][m][go].expected_waiting_time
                    Eth = theory_results[w][m][go][c].expected_waiting_time

                    if experiments[w][m][go].num_winning_generation_with_max > 10:
                        continue
                    
                    ax_comparison.scatter((Eth - Esim)/Esim, ch, color=GOColors[go] if c == 2 else "white",
                                          marker = {6: "o", 7:"s", 8:"D"}[w],
                                          s = {2: 20, 3: 60, 4: 100}[m],
                                          edgecolors=GOColors[go],
                                          label=f"W={w}, m={m}, go={go}, c={c}",)

            axdist.axvline(experiments[w][m][G1].max_generations, lw=2, color='#555', ls=':')
            axdelta.axvline(0, ls=":", lw=1, color="black")

            if wi == 0 and mi == 0:
                axdist.legend(frameon=False, loc="upper left", fontsize="small", bbox_to_anchor=(0,0.92))
            if wi == 0 and mi == 1:
                axdist.legend(handles=[
                    mlines.Line2D([], [], color='black', lw=1, label="Godot"),
                    mlines.Line2D([], [], color='black', lw=1, ls=CClassesLs[2], label=r"Theory $C=2$"),
                    mlines.Line2D([], [], color='black', lw=1, ls=CClassesLs[3], label=r"Theory $C=3$"),
                ], loc="upper left", fontsize="small", bbox_to_anchor=(0,0.92), frameon=False)

            axdist.set_xlim(2e6, 9e9)
            axdist.set_xscale("log")
            axdist.set_ylim(-0.05, 1.05)
            axdelta.set_xlim(-0.3,0.3)
            if wi == 0 or wi == 2:
                axdist.set_xlabel(r"$T_m$ (Generations)")
                axdelta.set_xlabel(r"$\xi$")
                axdelta.set_xticks([-0.2,0,0.2], labels=["-0.2", "0", "0.2"])
            if wi == 0:
                axdist.xaxis.set_label_position("top")
                axdelta.xaxis.set_label_position("top")
                axdist.tick_params(labelbottom=False, labeltop=True)
                axdelta.tick_params(labelbottom=False, labeltop=True)
            if wi == 1:
                axdist.tick_params(labelbottom=False, labeltop=False)
                axdelta.tick_params(labelbottom=False, labeltop=False)
            if mi == 0:
                axdist.set_ylabel(r"$F_{T_m}$")
            else:
                axdist.tick_params(labelleft=False, labelright=False)
            if mi == 2:
                axdelta.set_ylabel(r"$F_{T_m}$")
                axdelta.yaxis.set_label_position("right")
                axdelta.tick_params(labelleft=False, labelright=True)
            else:
                axdelta.tick_params(labelleft=False, labelright=False)

    l1 = ax_comparison.legend(handles=[
            mlines.Line2D([], [], color='black', marker='o', label=r"$W=6$", linestyle='None'),
            mlines.Line2D([], [], color='black', marker='s', label=r"$W=7$", linestyle='None'),
            mlines.Line2D([], [], color='black', marker='D', label=r"$W=8$", linestyle='None'),
        ], loc="upper left", fontsize="small", frameon=False, bbox_to_anchor=(0.67,0.78))
    ax_comparison.add_artist(l1)
    l2 = ax_comparison.legend(handles=[
            mlines.Line2D([], [], color=GOColors[G1], marker='o', label=GOsLabel[G1], linestyle='None'),
            mlines.Line2D([], [], color=GOColors[G0OF], marker='o', label=r"$\gamma=0$; Fixed", linestyle='None'),
            mlines.Line2D([], [], color=GOColors[G0OA], marker='o', label=r"$\gamma=0$; Arbitrary", linestyle='None'),
        ], loc="upper left", fontsize="small", frameon=False, bbox_to_anchor=(0.67,0.98))
    ax_comparison.add_artist(l2)
    l3 = ax_comparison.legend(handles=[
            mlines.Line2D([], [], color='black', marker='o', label=r"$m=2$", linestyle='None', markersize=5),
            mlines.Line2D([], [], color='black', marker='o', label=r"$m=3$", linestyle='None', markersize=8),
            mlines.Line2D([], [], color='black', marker='o', label=r"$m=4$", linestyle='None', markersize=11),
        ], loc="upper left", fontsize="small", frameon=False, bbox_to_anchor=(0.67,0.6))
    ax_comparison.add_artist(l3)
    ax_comparison.legend(handles=[
            mlines.Line2D([], [], color='black', marker='o', label=r"$C=2$", linestyle='None'),
            mlines.Line2D([], [], color='black', marker='o', label=r"$C=3$", linestyle='None', markeredgecolor="black", markerfacecolor='white'),
        ], loc="upper left", fontsize="small", frameon=False, bbox_to_anchor=(0.67,0.42))
    save(fig,"fig_multi_w_multi_m_neutral")

def fig_multi_m_multi_w_multi_s():
    suite = experiments_loader.Suite.load("sec-III-B").with_method_delta_stochastic()
    
    ws = [6,7,8]
    ms = [2,3,4]
    ss = [1.001, 1.01, 1.1, 2]
    G1OA = "ɣ1 - OA"
    G1OF = "ɣ1 - OF"
    G0OA = "ɣ0 - OA"
    G0OF = "ɣ0 - OF"
    GOs = [G1OF, G1OA, G0OF, G0OA]
    GOsLabel = {G1OA: r"$\gamma=1$; Arbitrary", G1OF: r"$\gamma=1$; Fixed", G0OA: r"$\gamma=0$; Arbitrary", G0OF: r"$\gamma=0$; Fixed"}
    GOls = {G1OA: "--",  G0OA: "-.", G1OF: "-", G0OF: ":"}
    scolor = {1.001: "red", 1.01: "blue", 1.1: "green", 2:"black"}

    def disallow_back_mutations(go):
        return go == G0OA or go == G0OF
    def require_fixed_order(go):
        return go == G0OF or go == G1OF

    experiments = {}
    theory_results = {}
    theory_results_c2 = {}
    for w in ws:
        experiments[w] = {}
        theory_results[w] = {}
        theory_results_c2[w] = {}
        for m in ms:
            experiments[w][m] = {}
            theory_results[w][m] = {}
            theory_results_c2[w][m] = {}
            for go in GOs:
                experiments[w][m][go] = {}
                theory_results[w][m][go] = {}
                theory_results_c2[w][m][go] = {}
                for s in ss:
                    name = f"III-B - {go} - W{w} - m{m} - {s:.3f} - ∆S"
                    experiments[w][m][go][s] = suite.with_name(name).experiment
                    subset = theory.with_m(m).with_W(w).with_fitness_type_mult().with_fitness_parameter(s).with_distance_classes(3).with_disallow_back_mutations(disallow_back_mutations(go)).with_require_fixed_order(require_fixed_order(go))
                    if not subset.has_result():
                        print(f"Calculating theory results for W={w}, m={m}, go={go}, s={s}")
                        subset.result # let it panic

                    if subset.with_stochastic_tunneling(False).has_result():
                        theory_results[w][m][go][s] = subset.with_stochastic_tunneling(False).result
                    else:
                        theory_results[w][m][go][s] = subset.results[0] # some of the theory results are incorrectgly labeled wrt stochastic tunneling.  the difference is minor, though, so we ignore this and just pick the first entry

                    subset = theory.with_m(m).with_W(w).with_fitness_type_mult().with_fitness_parameter(s).with_distance_classes(2).with_disallow_back_mutations(disallow_back_mutations(go)).with_require_fixed_order(require_fixed_order(go))
                    if not subset.has_result():
                        print(f"Calculating theory results for W={w}, m={m}, go={go}, s={s}")
                        subset.result # let it panic

                    if subset.with_stochastic_tunneling(False).has_result():
                        theory_results_c2[w][m][go][s] = subset.with_stochastic_tunneling(False).result
                    else:
                        theory_results_c2[w][m][go][s] = subset.results[0] # some of the theory results are incorrectgly labeled wrt stochastic tunneling.  the difference is minor, though, so we ignore this and just pick the first entry



    fig = plt.figure(layout="tight", figsize = [(4+1)*3,4*3], dpi= 200)
    gs = gridspec.GridSpec(3,3,figure=fig,wspace=0,hspace=0)

    Etm_sim = {}
    Etm_th = {}
    chisq = {}
    xiE = {}

    sharex_dist=None
    sharex_delta=None
    for w in ws:
        wi = ws.index(w)
        sharey=None
        Etm_sim[w], Etm_th[w], chisq[w], xiE[w] = {}, {}, {}, {}
        for m in ms:
            mi = ms.index(m)
            sgs = gridspec.GridSpecFromSubplotSpec(1,2,subplot_spec=gs[wi, mi], wspace=0, width_ratios=[4,1])
            axdist = fig.add_subplot(sgs[0,0], sharex = sharex_dist, sharey = sharey)
            if sharex_dist == None:
                sharex_dist = axdist
            if sharey == None:
                sharey = axdist
            axdelta = fig.add_subplot(sgs[0,1], sharex = sharex_delta, sharey=sharey)
            if sharex_delta == None:
                sharex_delta = axdelta
            Etm_sim[w][m], Etm_th[w][m], chisq[w][m], xiE[w][m] = {}, {}, {}, {}

            axdist.text(0.03, 0.97, f"$W={w}; m={m};B={experiments[w][m][G1OA][2].num_populations}$", fontsize=12, horizontalalignment="left", verticalalignment="top", transform=axdist.transAxes)
            for go in GOs:
                Etm_sim[w][m][go], Etm_th[w][m][go], chisq[w][m][go], xiE[w][m][go] = [], [], [], []

                for s in ss:
                    axdist.plot(experiments[w][m][go][s].cumulative_x, experiments[w][m][go][s].cumulative_winning_generation, lw=2, color=scolor[s], ls=GOls[go], alpha=0.5)
                    axdist.plot(theory_results[w][m][go][s].cumulative_x, theory_results[w][m][go][s].cumulative_y, lw=1, color=scolor[s], ls=GOls[go])
                    axdist.plot(theory_results_c2[w][m][go][s].cumulative_x, theory_results_c2[w][m][go][s].cumulative_y, lw=1, color=scolor[s], ls=GOls[go], alpha=0.2)
                    d, quartiles = delta_sim_theory(experiments[w][m][go][s], theory_results[w][m][go][s])
                    axdelta.plot(d, quartiles, lw=1, color=scolor[s], ls=GOls[go])
                    ch, _ = chisq_sim_theory(experiments[w][m][go][s], theory_results[w][m][go][s])
                    chisq[w][m][go].append(ch)
                    Etm_sim[w][m][go].append(experiments[w][m][go][s].expected_waiting_time)
                    Etm_th[w][m][go].append(theory_results[w][m][go][s].expected_waiting_time)
                    xiE[w][m][go].append((theory_results[w][m][go][s].expected_waiting_time - experiments[w][m][go][s].expected_waiting_time)/experiments[w][m][go][s].expected_waiting_time)

            axdist.axvline(experiments[w][m][G1OA][2].max_generations, lw=2, color='#555', ls=':')
            axdelta.axvline(0, ls=":", lw=1, color="black")

            if wi == 0 and mi == 0:
                axdist.legend(handles=[
                    mlines.Line2D([], [], color='black', lw=1, label=r"$s=2$"),
                    mlines.Line2D([], [], color='green', lw=1, label=r"$s=1.1$"),
                    mlines.Line2D([], [], color='blue', lw=1,  label=r"$s=1.01$"),
                    mlines.Line2D([], [], color='red', lw=1, label=r"$=1.001$"),
                ], loc="lower right", fontsize="small", bbox_to_anchor=(0.9,0.02), frameon=False)
            if wi == 0 and mi == 1:
                axdist.legend(handles=[
                    mlines.Line2D([], [], color='black', ls=GOls[G1OF], label=GOsLabel[G1OF]),
                    mlines.Line2D([], [], color='black', ls=GOls[G0OF], label=GOsLabel[G0OF]),
                    mlines.Line2D([], [], color='black', ls=GOls[G1OA], label=GOsLabel[G1OA]),
                    mlines.Line2D([], [], color='black', ls=GOls[G0OA], label=GOsLabel[G0OA]),
                ], loc="lower right", fontsize="small", bbox_to_anchor=(0.95,0.02), frameon=False)

            if wi == 0 and mi == 2:
                axdist.legend(handles=[
                    mlines.Line2D([], [], color='black', lw=2, label="Godot", alpha=0.5),
                    mlines.Line2D([], [], color='black', lw=1, label=r"Theory $C=3$"),
                    mlines.Line2D([], [], color='black', lw=1, label=r"Theory $C=2$", alpha=0.2),
                ], loc="lower right", fontsize="small", bbox_to_anchor=(0.95,0.02), frameon=False)

            axdist.set_xlim(2e2, 9e9)
            axdist.set_xscale("log")
            axdist.set_ylim(-0.05, 1.1)
            axdelta.set_xlim(-0.3,0.3)
            if wi == 0 or wi == 2:
                axdist.set_xlabel(r"$T_m$ (Generations)")
                axdelta.set_xlabel(r"$\xi$")
                axdelta.set_xticks([-0.2,0,0.2], labels=["-0.2", "0", "0.2"])
            if wi == 0:
                axdist.xaxis.set_label_position("top")
                axdelta.xaxis.set_label_position("top")
                axdist.tick_params(labelbottom=False, labeltop=True)
                axdelta.tick_params(labelbottom=False, labeltop=True)
            if wi == 1:
                axdist.tick_params(labelbottom=False, labeltop=False)
                axdelta.tick_params(labelbottom=False, labeltop=False)
            if mi == 0:
                axdist.set_ylabel(r"$F_{T_m}$")
            else:
                axdist.tick_params(labelleft=False, labelright=False)
            if mi == 2:
                axdelta.set_ylabel(r"$F_{T_m}$")
                axdelta.yaxis.set_label_position("right")
                axdelta.tick_params(labelleft=False, labelright=True)
            else:
                axdelta.tick_params(labelleft=False, labelright=False)
    save(fig,"fig_multi_w_multi_m_multi_s")

    mcolors = {2: "black", 3: "blue", 4: "red"}
    fig = plt.figure(layout="constrained", figsize = [3*4,1*4], dpi= 200)
    gs = gridspec.GridSpec(1,3,figure=fig,wspace=0)
    ax_mean_tm = fig.add_subplot(gs[0,0])
    ax_chisq = fig.add_subplot(gs[0, 1])
    gs_right = gridspec.GridSpecFromSubplotSpec(2, 1, subplot_spec=gs[0, 2], hspace=0)
    ax_dist = fig.add_subplot(gs_right[0, 0])
    ax_d1_dist = fig.add_subplot(gs_right[1, 0], sharex=ax_dist, sharey=ax_dist)
    
    ss_x = np.array(ss)-1
    for w in ws:
        for m in ms:
            for go in GOs:
                ax_mean_tm.plot(ss_x, Etm_sim[w][m][go], lw=1, color=mcolors[m], ls = GOls[go])
                for s in ss:
                    ax_chisq.plot((xiE[w][m][go][ss.index(s)]), chisq[w][m][go][ss.index(s)],
                                      color=mcolors[m],
                                      marker={6: "o", 7:"s", 8:"D"}[w], 
                                      markersize = {1.001: 3, 1.01: 5, 1.1: 7, 2: 9}[s],
                                      fillstyle= {G0OF: "none", G0OA: "right", G1OA: "left", G1OF:"full"}[go], alpha=0.5)
                    
    ax_mean_tm.text(1.03, 1.5e5, "$W=6$",fontsize=8, verticalalignment="center", color="black")
    ax_mean_tm.text(1.03, 7e6, "$W=7$",fontsize=8, verticalalignment="center", color="black")
    ax_mean_tm.text(1.03, 5e7, "$W=8$",fontsize=8, verticalalignment="center", color="black")

    l1 = ax_mean_tm.legend(handles=[
        mlines.Line2D([], [], color='black', ls=GOls[G1OF], label=GOsLabel[G1OF]),
        mlines.Line2D([], [], color='black', ls=GOls[G0OF], label=GOsLabel[G0OF]),
        mlines.Line2D([], [], color='black', ls=GOls[G1OA], label=GOsLabel[G1OA]),
        mlines.Line2D([], [], color='black', ls=GOls[G0OA], label=GOsLabel[G0OA]),
    ], loc="lower left", fontsize=7, bbox_to_anchor=(0,0), frameon=False)
    ax_mean_tm.add_artist(l1)
    l2 = ax_mean_tm.legend(handles=[
        mlines.Line2D([], [], color=mcolors[4], lw=1, label=r"$m=4$"),
        mlines.Line2D([], [], color=mcolors[3], lw=1, label=r"$m=3$"),
        mlines.Line2D([], [], color=mcolors[2], lw=1, label=r"$m=2$"),
    ], loc="lower left", fontsize=7, bbox_to_anchor=(0.32,0), frameon=False)

    
    ax_chisq.add_artist(ax_chisq.legend(handles=[
            mlines.Line2D([], [], color='black', marker='o', label=r"$W=6$", linestyle='None',markersize=4),
            mlines.Line2D([], [], color='black', marker='s', label=r"$W=7$", linestyle='None',markersize=4),
            mlines.Line2D([], [], color='black', marker='D', label=r"$W=8$", linestyle='None',markersize=4),
        ], loc="upper left", fontsize=7, frameon=False, bbox_to_anchor=(0.76,0.73)))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
            mlines.Line2D([], [], color=mcolors[2], marker='o', label=r"$m=2$", linestyle='None',markersize=4),
            mlines.Line2D([], [], color=mcolors[3], marker='o', label=r"$m=3$", linestyle='None',markersize=4),
            mlines.Line2D([], [], color=mcolors[4], marker='o', label=r"$m=4$", linestyle='None',markersize=4),
        ], loc="upper left", fontsize=7, frameon=False, bbox_to_anchor=(0.76,0.59)))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
            mlines.Line2D([], [], color="black", marker='o', fillstyle="full", label=r"$\gamma=1;$F", linestyle='None',markersize=4),
            mlines.Line2D([], [], color="black", marker='o', fillstyle="none", label=r"$\gamma=0;$F", linestyle='None',markersize=4),
            mlines.Line2D([], [], color="black", marker='o', fillstyle="left", label=r"$\gamma=1;$A", linestyle='None',markersize=4),
            mlines.Line2D([], [], color="black", marker='o', fillstyle="right", label=r"$\gamma=0;$A", linestyle='None',markersize=4),
        ], loc="upper left", fontsize=7, frameon=False, bbox_to_anchor=(0.76,0.45)))
    ax_chisq.legend(handles=[
            mlines.Line2D([], [], color="black",markersize=2, marker='o', label=r"$s=1.001$", linestyle='None'),
            mlines.Line2D([], [], color="black",markersize=4, marker='o', label=r"$s=1.01$", linestyle='None'),
            mlines.Line2D([], [], color="black",markersize=6, marker='o', label=r"$s=1.1$", linestyle='None'),
            mlines.Line2D([], [], color="black",markersize=8, marker='o', label=r"$s=2$", linestyle='None'),
        ], loc="upper left", fontsize=7, frameon=False, bbox_to_anchor=(0.76,0.25))

    ax_mean_tm.set_xlim(7e-4, 2.4)
    ax_mean_tm.set_xscale("log")
    ax_mean_tm.set_yscale("log")
    ax_mean_tm.set_ylabel(r"$E(T_m)$")
    ax_mean_tm.set_xlabel(r"$s$")
    ax_mean_tm.set_xticks(ss_x, labels=ss)

    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_yscale("log")
    ax_chisq.set_xlim(-0.33, 0.65)

    experiment = experiments[7][3][G1OA][2]
    ax_dist.text(0.04, 0.95, r"$W=7; m=3; s=2; \gamma=1;$ Arbitrary", fontsize=8, horizontalalignment="left", verticalalignment="top", transform=ax_dist.transAxes)
    ax_dist.plot(experiment.generation_bin_centers, experiment.normalized_binned_winning_generation, color="black")
    trufa = []
    trufa_one_neutral = []
    trufa_two_neutral = []
    trufa_three_neutral = []
    for starting_distances in experiment.starting_distance_distribution:
        num_d_leq_1_m1 = starting_distances[0][0:2].sum()
        num_d_leq_1_m2 = starting_distances[1][0:2].sum()
        num_d_leq_1_m3 = starting_distances[2][0:2].sum()
        num_neutral = (1 if num_d_leq_1_m1 == 0 else 0) + (1 if num_d_leq_1_m2 == 0 else 0) + (1 if num_d_leq_1_m3 == 0 else 0)
        trufa.append(num_neutral > 0)
        trufa_one_neutral.append(num_neutral == 1)
        trufa_two_neutral.append(num_neutral == 2)
        trufa_three_neutral.append(num_neutral == 3)
    ax_d1_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_one_neutral) / experiment.num_populations * 100, color="blue")
    ax_d1_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_two_neutral) / experiment.num_populations * 100, color="green")
    ax_d1_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_three_neutral) / experiment.num_populations * 100, color="red")
    ax_d1_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa) / experiment.num_populations * 100, color="black")

    ax_d1_dist.vlines(np.mean(experiment.winning_generation_with_max[trufa]),-1,11.5, lw=1, color='black', ls=':')    
    ax_d1_dist.vlines(np.mean(experiment.winning_generation_with_max[trufa_one_neutral]),-1,8, lw=1, color='blue', ls=':')    
    ax_d1_dist.vlines(np.mean(experiment.winning_generation_with_max[trufa_two_neutral]),-1,3.5, lw=1, color='green', ls=':')    
    ax_d1_dist.vlines(np.mean(experiment.winning_generation_with_max[trufa_three_neutral]),-1,0.5, lw=1, color='red', ls=':')    
    
    ax_d1_dist.plot(experiment.generation_bin_centers, experiment.normalized_binned_winning_generation, alpha=0.2, color="black")

    ax_d1_dist.legend(handles=[
        mlines.Line2D([], [], color='black', lw=1, alpha=0.2, label='All'),
        mlines.Line2D([], [], color='black', lw=1, label=r"$M(\delta_\text{min} > 1)>0$"),
        mlines.Line2D([], [], color='blue', lw=1, label=r"$M=1$"),
        mlines.Line2D([], [], color='green', lw=1, label=r"$M=2$"),
        mlines.Line2D([], [], color='red', lw=1, label=r"$M=3$"),
    ], loc="upper left", fontsize=7, frameon=False, ncols=3)

    ax_dist.set_xscale("log")
    ax_dist.set_xlim(2e2, 2e9)
    ax_dist.set_ylim(-1,14)
    ax_dist.set_yticks([0,5,10], labels=["0","5","10"])
    ax_dist.set_yticks(minor=True, ticks=[1,2,3,4,6,7,8,9,11,12,13,14])
    ax_dist.set_ylabel("% Populations")
    ax_dist.tick_params(labelbottom=False)
    ax_dist.legend(loc="upper left", fontsize="small", frameon=False)
    ax_dist.xaxis.set_label_position("top")

    ax_d1_dist.set_ylabel("% Populations")
    ax_d1_dist.set_xlabel("$T_m$")
    ax_d1_dist.set_yticks([0,5,10], labels=["0","5","10"])
    ax_d1_dist.set_yticks(minor=True, ticks=[1,2,3,4,6,7,8,9,11,12,13,14])

    ax_mean_tm.text(0.95, 0.95, "A", ha="center", va="center", transform=ax_mean_tm.transAxes, fontsize=14, fontweight="bold")
    ax_chisq.text(0.95, 0.95, "B", ha="center", va="center", transform=ax_chisq.transAxes, fontsize=14, fontweight="bold")
    ax_dist.text(0.95, 0.9, "C", ha="center", va="center", transform=ax_dist.transAxes, fontsize=14, fontweight="bold")
    ax_d1_dist.text(0.95, 0.9, "D", ha="center", va="center", transform=ax_d1_dist.transAxes, fontsize=14, fontweight="bold")


    save(fig, "fig_multi_w_multi_m_multi_s_chisq")

def fig_ncs():
    suite = experiments_loader.Suite.load("sec-III-C")
    neutral_suite = experiments_loader.Suite.load("sec-III-A").with_method_delta_stochastic()
    selection_suite = experiments_loader.Suite.load("sec-III-B").with_method_delta_stochastic()
    ws = [6,7]
    ms = [2,3]
    experiments = {}
    theory_results = {}
    for w in ws:
        experiments[w] = {}
        theory_results[w] = {}
        for m in ms:
            name = f"III-C - ɣ1 - OA - W{w} - m{m} - CF2 - ∆S"
            experiments[w][m] = suite.with_name(name).experiment
            theory_results[w][m] = theory.with_fitness_type_necessary_coordination().with_distance_classes(3).with_disallow_back_mutations(False).with_require_fixed_order(False).with_fitness_parameter(2.0).with_W(w).with_m(m).result

    fig = plt.figure(layout="tight", figsize = [4*2+1+0.1,4], dpi= 200)
    gs = gridspec.GridSpec(1,4,figure=fig, wspace=0, width_ratios=[4,1,0.1,4])
    ax_ftm = fig.add_subplot(gs[0,0])
    ax_delta = fig.add_subplot(gs[0,1], sharey=ax_ftm)


    gs_right = gridspec.GridSpecFromSubplotSpec(2,1,subplot_spec=gs[0,3], hspace = 0)
    ax_dist = fig.add_subplot(gs_right[0,0])
    ax_hit_dist = fig.add_subplot(gs_right[1,0], sharex=ax_dist, sharey=ax_dist)


    color = {(6,2):"blue", (6,3):"green", (7,2):"orange", (7,3):"red"}
    for w in ws:
        for m in ms:
            ax_ftm.plot(experiments[w][m].cumulative_x, experiments[w][m].cumulative_winning_generation, lw=2,  color=color[(w,m)])
            ax_ftm.plot(theory_results[w][m].cumulative_x, theory_results[w][m].cumulative_y, lw=1,  ls=":", color=color[(w,m)])
            d, quartiles = delta_sim_theory(experiments[w][m], theory_results[w][m])
            ax_delta.plot(d, quartiles, lw=1, color=color[(w,m)])

    ax_ftm.add_artist(ax_ftm.legend(frameon=False, fontsize="small", loc="upper left", bbox_to_anchor=(0,0.95), handles=[
        mlines.Line2D([], [], color='black', lw=2, label="Godot NCS"),
        mlines.Line2D([], [], color='black', lw=1, ls=":", label=r"Theory $C=3$"),
    ]))
    ax_ftm.add_artist(ax_ftm.legend(frameon=False, fontsize="small", loc="upper left", bbox_to_anchor=(0,0.77), handles=[
        mlines.Line2D([], [], color='blue', lw=1, label=f"$W=6, m=2, B={experiments[6][2].num_populations}$"),
        mlines.Line2D([], [], color='green', lw=1, label=f"$W=6, m=3, B={experiments[6][3].num_populations}$"),
        mlines.Line2D([], [], color='orange', lw=1, label=f"$W=7, m=2, B={experiments[7][2].num_populations}$"),
        mlines.Line2D([], [], color='red', lw=1, label=f"$W=7, m=3, B={experiments[7][3].num_populations}$"),
    ]))

    ax_delta.axvline(0, ls=":", lw=1, color="black")
    ax_delta.set_xlabel(r"$\xi$")
    ax_delta.set_xlim(-0.3,0.3)
    ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
    ax_delta.tick_params(labelleft=False, labelright=False)

    ax_ftm.set_xlim(2e2, 9e9)
    ax_ftm.set_xscale("log")
    ax_ftm.set_ylim(-0.05, 1.05)
    ax_ftm.set_xlabel(r"$T_m$ (Generations)")
    ax_ftm.set_ylabel(r"$F_{T_m}$")
    ax_ftm.legend(frameon=False, fontsize="small", loc="upper left")

    experiment = experiments[6][3]
    equivalent = neutral_suite.with_name(f"III-A - ɣ1 - OA - W6 - m2 - ∆S").experiment
    selection = selection_suite.with_name(f"III-B - ɣ1 - OA - W6 - m3 - 2.000 - ∆S").experiment

    ax_dist.plot(experiment.generation_bin_centers, experiment.normalized_binned_winning_generation, lw=2, color="black", label="NCS; $W=6; m=3$")
    ax_dist.plot(selection.generation_bin_centers, selection.normalized_binned_winning_generation, lw=1, ls="--", color="black", label="s=2; $W=6; m=3$")
    ax_dist.plot(equivalent.generation_bin_centers, equivalent.normalized_binned_winning_generation, lw=1, ls=":", color="black", label="Neutral; $W=6; m=2$")
    ax_dist.legend(frameon=False, fontsize="small", loc="upper right")

    trufa_is_1_away = []
    trufa_is_2_away_easy = []
    trufa_is_2_away_hard = []
    trufa_is_more_than_2_away = []
    for starting_distances in experiment.starting_distance_distribution:
        m1_has_0 = starting_distances[0][0] > 0
        m2_has_0 = starting_distances[1][0] > 0
        m3_has_0 = starting_distances[2][0] > 0
        m1_has_1 = starting_distances[0][1] > 0
        m2_has_1 = starting_distances[1][1] > 0
        m3_has_1 = starting_distances[2][1] > 0
        m1_has_2 = starting_distances[0][2] > 0
        m2_has_2 = starting_distances[1][2] > 0
        m3_has_2 = starting_distances[2][2] > 0
        is_0_away = m1_has_0 and m2_has_0 and m3_has_0
        is_1_away = False
        if m1_has_0 and m2_has_0 and m3_has_1:
            is_1_away = True
        if m1_has_0 and m3_has_0 and m2_has_1:
            is_1_away = True
        if m2_has_0 and m3_has_0 and m1_has_1:
            is_1_away = True
        trufa_is_1_away.append(is_1_away)
        is_2_away_easy = False
        is_2_away_hard = False
        if m1_has_0 and m2_has_1 and m3_has_1:
            is_2_away_easy = True
        if m2_has_0 and m1_has_1 and m3_has_1:
            is_2_away_easy = True
        if m3_has_0 and m1_has_1 and m2_has_1:
            is_2_away_easy = True
        if m1_has_0 and m2_has_0 and m3_has_2:
            is_2_away_hard = True
        if m1_has_0 and m3_has_0 and m2_has_2:
            is_2_away_hard = True
        if m2_has_0 and m3_has_0 and m1_has_2:
            is_2_away_hard = True
        trufa_is_2_away_easy.append(is_2_away_easy and not is_1_away and not is_0_away)
        trufa_is_2_away_hard.append(is_2_away_hard and not is_1_away and not is_0_away)
        trufa_is_more_than_2_away.append(not is_2_away_easy and not is_2_away_hard and not is_1_away and not is_0_away)

    print("Num 1-away:", sum(trufa_is_1_away))
    print("Num 2-away (easy):", sum(trufa_is_2_away_easy))
    print("Num 2-away (hard):", sum(trufa_is_2_away_hard))
    print("Num >2-away:", sum(trufa_is_more_than_2_away)) 

    ax_hit_dist.plot(experiment.generation_bin_centers, experiment.normalized_binned_winning_generation, lw=1, color="black" , alpha=0.2)
    ax_hit_dist.plot(selection.generation_bin_centers, selection.normalized_binned_winning_generation, lw=1, ls="--", color="black", alpha=0.2)
    ax_hit_dist.plot(equivalent.generation_bin_centers, equivalent.normalized_binned_winning_generation, lw=1, ls=":", color="black", alpha=0.2)

    ax_hit_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_is_1_away) / experiment.num_populations * 100, lw=1, color="blue", label="One-away")
    ax_hit_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_is_2_away_easy) / experiment.num_populations * 100, lw=1, color="orange", label="Two-away")
    ax_hit_dist.plot(experiment.generation_bin_centers, experiment.binned_winning_generation_subset(trufa_is_more_than_2_away) / experiment.num_populations * 100, lw=1, color="red", label="More than two-away")
    ax_hit_dist.legend(frameon=False, fontsize="small", loc="upper right")

    ax_dist.tick_params(labelleft=False, labelright=True)
    ax_hit_dist.tick_params(labelleft=False, labelright=True)
    ax_dist.yaxis.set_label_position("right")
    ax_hit_dist.yaxis.set_label_position("right")
    ax_dist.set_xscale("log")
    ax_dist.set_xlim(2e2, 9e9)    
    ax_dist.set_ylim(-1, 25)
    ax_hit_dist.set_xlabel(r"$T_m$")
    ax_dist.set_ylabel(r"% Populations")
    ax_hit_dist.set_ylabel(r"% Populations")
    
    ax_ftm.text(0.05, 0.95, "A", ha="center", va="center", transform=ax_ftm.transAxes, fontsize=14, fontweight="bold")
    ax_dist.text(0.05, 0.9, "B", ha="center", va="center", transform=ax_dist.transAxes, fontsize=14, fontweight="bold")
    ax_hit_dist.text(0.05, 0.9, "C", ha="center", va="center", transform=ax_hit_dist.transAxes, fontsize=14, fontweight="bold")



    save(fig, "fig_ncs")

def fig_diploid_no_recombination():
    ms = [1,2]
    ss = ["Neutral", "1e-2", "1e0"]
    s_label = {"Neutral": "Neutral", "1e-2": r"$\Delta s=0.01$", "1e0": r"$\Delta s=1$"}
    B = {"Neutral": 100, "1e-2": 200, "1e0": 1000}
    expression = ["dominant", "recessive", "multiplicative-recessive", "codominant-recessive"]
    def allowed_combintation(s, e):
        if s == "Neutral":
            return e in ["dominant", "recessive"]
        return True
    expression_colors = {"dominant": "blue", "recessive": "red", "multiplicative-recessive": "green", "codominant-recessive": "orange"}
    experiments = {}
    suite = experiments_loader.Suite.load("sec-IV-A")
    for m in ms:
        experiments[m] = {}
        for s in ss:
            experiments[m][s] = {}
            for e in expression:
                if not allowed_combintation(s, e):
                    continue
                name = f"IV-A - {s} - {e} - W6 - m{m} - pop5000"
                experiments[m][s][e] = suite.with_name(name).experiment
            name = f"IV-A - {s} - haploid - W6 - m{m} - pop10000"
            experiments[m][s]["haploid"] = suite.with_name(name).experiment
    
    max_generations = experiments[1]["Neutral"]["dominant"].max_generations

    fig = plt.figure(layout="tight", figsize=[(4+1)*3, 4*2], dpi=200)
    gs = gridspec.GridSpec(2,6,figure=fig,wspace=0,hspace=0, width_ratios=[4,1,4,1,4,1])
    share_ax_dist = None
    share_ax_delta = None
    xi_E = {}
    chisq_nu = {}
    for m in ms:
        i = ms.index(m)
        xi_E[m] = {}
        chisq_nu[m] = {}
        for s in ss:
            j = ss.index(s)
            if i == 1 and j == 0:
                continue

            xi_E[m][s] = {}
            chisq_nu[m][s] = {}

            ax_dist = fig.add_subplot(gs[i,2*j], sharex=share_ax_dist, sharey=share_ax_dist)
            if share_ax_dist == None:
                share_ax_dist = ax_dist
            ax_delta = fig.add_subplot(gs[i,2*j+1], sharey=ax_dist, sharex=share_ax_delta)
            if share_ax_delta == None:
                share_ax_delta = ax_delta
            if j == 0:
                ax_dist.set_ylabel("$F_{T_m}$")
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 1:
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 2:
                ax_delta.set_ylabel("$F_{T_m}$")
                ax_delta.yaxis.set_label_position("right")
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=True)
            if i == 0:
                ax_dist.xaxis.set_label_position("top")
                ax_delta.xaxis.set_label_position("top")
                ax_dist.tick_params(labelbottom=False, labeltop=True)
                ax_delta.tick_params(labelbottom=False, labeltop=True)
            ax_dist.set_xlabel("$T_m$ (Generations)")
            ax_delta.set_xlabel(r"$\xi$")

            ax_dist.text(0.05, 0.97, f"$W=6; m={m};${s_label[s]}$;B={experiments[m][s]["dominant"].num_populations}$", ha="left", va="top", transform=ax_dist.transAxes, fontsize=12)

            ax_dist.plot(experiments[m][s]["haploid"].cumulative_x, experiments[m][s]["haploid"].cumulative_winning_generation, lw=1, ls="--", color="black", label="Haploid")
            for e in expression:
                if not allowed_combintation(s, e):
                    continue
                exp = experiments[m][s][e]
                ax_dist.plot(exp.cumulative_x, exp.cumulative_winning_generation, lw=1, color=expression_colors[e])
                d, quartiles = delta_sim_sim(exp, experiments[m][s]["haploid"])
                ax_delta.plot(d, quartiles, lw=1, color=expression_colors[e])
                chisq_nu[m][s][e], xi_E[m][s][e] = chisq_xiE_sim_sim(exp, experiments[m][s]["haploid"])

            ax_dist.set_xlim(2e1, 2e8)
            ax_dist.set_xscale("log")
            ax_dist.set_ylim(-0.05, 1.15)
            ax_delta.set_xlim(-0.3,0.3)
            ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
            ax_delta.axvline(0, ls=":", lw=1, color="black")
            ax_dist.axvline(max_generations, lw=1, color='#555', ls=':')

            if i == 0 and j == 0:
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color='black', lw=1, label="Haploid ($N = 10k$)", ls="--"),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0,0.92), frameon=False))
                ax_dist.text(0.025,0.82, "Diploid ($N/2 = 5k$)", fontsize=10, ha="left", va="top", transform=ax_dist.transAxes)
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color=expression_colors["dominant"], lw=1, label="Dominant"),
                    mlines.Line2D([], [], color=expression_colors["recessive"], lw=1, label="Recessive"),
                    mlines.Line2D([], [], color=expression_colors["multiplicative-recessive"], lw=1, label="Multiplicative Recessive"),
                    mlines.Line2D([], [], color=expression_colors["codominant-recessive"], lw=1, label="Codominant Recessive"),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0.03,0.79), frameon=False))


    gs = gridspec.GridSpecFromSubplotSpec(2,2,subplot_spec=gs[1,0:2], hspace=0, wspace=0, width_ratios=[1,0.02], height_ratios=[0.02*5/4,1])
    ax_chisq = fig.add_subplot(gs[1,0])
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    for m in ms:
        for s in ss:
            if m == 2 and s == "Neutral":
                continue
            for e in expression:
                if not allowed_combintation(s, e):
                    continue
                ax_chisq.plot((xi_E[m][s][e]), chisq_nu[m][s][e],
                              color=expression_colors[e],
                              marker={1: "o", 2:"o"}[m], 
                              markersize = { "Neutral": 3, "1e-2": 6, "1e0": 9}[s],
                              fillstyle= "none" if m == 1 else "full",
                              label=f"$m={m};${s_label[s]}$;{e.replace('-',' ')}$")

    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=1$", linestyle='None', markersize=6, fillstyle="none"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=2$", linestyle='None', markersize=6, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.62,1), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color=expression_colors["dominant"], marker='o', linestyle='None', markersize=6, label="Dominant"),
        mlines.Line2D([], [], color=expression_colors["recessive"], marker='o', linestyle='None', markersize=6, label="Recessive"),
        mlines.Line2D([], [], color=expression_colors["multiplicative-recessive"], marker='o', linestyle='None', markersize=6, label="Multiplicative Recessive"),
        mlines.Line2D([], [], color=expression_colors["codominant-recessive"], marker='o', linestyle='None', markersize=6, label="Codominant Recessive"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.15,1), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color="black",markersize=3, marker='o', label=s_label["Neutral"], linestyle='None'),
        mlines.Line2D([], [], color="black",markersize=6, marker='o', label=s_label["1e-2"], linestyle='None'),
        mlines.Line2D([], [], color="black",markersize=9, marker='o', label=s_label["1e0"], linestyle='None'),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.62,0.85), handletextpad=0.4))
    ax_chisq.set_yscale("log")
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    save(fig, "fig_diploid_no_recombination")


def fig_diploid_no_recombination_large_mw():
    ws = [6,7,8]
    ms = [1,2,3]
    ss = ["1.1", "2"]
    s_lw = {"1.1": 1, "2": 2}
    expression = ["dominant", "multiplicative-recessive", "haploid"]
    def allowed_combintation(m, w):
        if m==3 and w ==8:
            return False
        return True
    expression_colors = {"dominant": "blue", "multiplicative-recessive": "green", "haploid": "black"}
    expression_ls = {"dominant": "-", "multiplicative-recessive": "-", "haploid": "--"}
    experiments = {}
    suite = experiments_loader.Suite.load("sec-IV-B")
    for w in ws:
        experiments[w] = {}
        for m in ms:
            experiments[w][m] = {}
            if not allowed_combintation(m,w):
                continue
            for s in ss:
                experiments[w][m][s] = {}
                for e in expression:
                    name = f"IV-B - {s} - {e} - W{w} - m{m}"
                    experiments[w][m][s][e] = suite.with_name(name).experiment
    
    max_generations = experiments[8][2]["1.1"]["dominant"].max_generations

    fig = plt.figure(layout="tight", figsize=[(4+1)*3, 4*3], dpi=200)
    gs = gridspec.GridSpec(3,6,figure=fig,wspace=0,hspace=0, width_ratios=[4,1,4,1,4,1])
    share_ax_dist = None
    share_ax_delta = None
    xi_E = {}
    chisq_nu = {}
    for w in ws:
        i = ws.index(w)
        xi_E[w] = {}
        chisq_nu[w] = {}
        for m in ms:
            j = ms.index(m)
            xi_E[w][m] = {}
            chisq_nu[w][m] = {}
            if not allowed_combintation(m,w):
                continue

            ax_dist = fig.add_subplot(gs[i,2*j], sharex=share_ax_dist, sharey=share_ax_dist)
            if share_ax_dist == None:
                share_ax_dist = ax_dist
            ax_delta = fig.add_subplot(gs[i,2*j+1], sharey=ax_dist, sharex=share_ax_delta)
            if share_ax_delta == None:
                share_ax_delta = ax_delta
            if j == 0:
                ax_dist.set_ylabel("$F_{T_m}$")
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 1:
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 2:
                ax_delta.set_ylabel("$F_{T_m}$")
                ax_delta.yaxis.set_label_position("right")
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=True)
            if i == 0:
                ax_dist.set_xlabel("$T_m$ (Generations)")
                ax_delta.set_xlabel(r"$\xi$")
                ax_dist.xaxis.set_label_position("top")
                ax_delta.xaxis.set_label_position("top")
                ax_dist.tick_params(labelbottom=False, labeltop=True)
                ax_delta.tick_params(labelbottom=False, labeltop=True)
            elif i == 1:
                ax_dist.tick_params(labelbottom=False, labeltop=False)
                ax_delta.tick_params(labelbottom=False, labeltop=False)
            elif i == 2:
                ax_dist.set_xlabel("$T_m$ (Generations)")
                ax_delta.set_xlabel(r"$\xi$")

            ax_dist.text(0.05, 0.97, f"$W={w}; m={m}; B=({experiments[w][m]["1.1"]["dominant"].num_populations},{experiments[w][m]["2"]["dominant"].num_populations})$", ha="left", va="top", transform=ax_dist.transAxes, fontsize=12)
            for s in ss:
                xi_E[w][m][s] = {}
                chisq_nu[w][m][s] = {}
                for e in expression:
                    exp = experiments[w][m][s][e]
                    ax_dist.plot(exp.cumulative_x, exp.cumulative_winning_generation, lw=s_lw[s], color=expression_colors[e], ls=expression_ls[e])
                    if e == "haploid":
                        continue
                    d, quartiles = delta_sim_sim(exp, experiments[w][m][s]["haploid"])
                    ax_delta.plot(d, quartiles, lw=s_lw[s], color=expression_colors[e])
                    chisq_nu[w][m][s][e], xi_E[w][m][s][e] = chisq_xiE_sim_sim(exp, experiments[w][m][s]["haploid"])
        
            ax_dist.set_xlim(2e1, 2e8)
            ax_dist.set_xscale("log")
            ax_dist.set_ylim(-0.05, 1.15)
            ax_delta.set_xlim(-0.3,0.3)
            ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
            ax_delta.axvline(0, ls=":", lw=1, color="black")
            ax_dist.axvline(max_generations, lw=1, color='#555', ls=':')

            if i == 0 and j == 2:
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color='black', lw=1, label="Haploid ($N = 10k$)", ls="--"),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0,0.92), frameon=False))
                ax_dist.text(0.025,0.82, "Diploid ($N/2 = 5k$)", fontsize=10, ha="left", va="top", transform=ax_dist.transAxes)
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color=expression_colors["dominant"], lw=1, label="Dominant"),
                    mlines.Line2D([], [], color=expression_colors["multiplicative-recessive"], lw=1, label="Mult. Rec."),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0.03,0.79), frameon=False))
            if i == 0 and j == 1:
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color="black",  label=r"$s=1.1$", ls="-", lw=s_lw["1.1"]),
                    mlines.Line2D([], [], color="black",  label=r"$s=2$", ls="-", lw=s_lw["2"]),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0,0.92), frameon=False))

    gs = gridspec.GridSpecFromSubplotSpec(2,2,subplot_spec=gs[2,4:6], hspace=0, wspace=0, width_ratios=[0.02,1], height_ratios=[0.02*5/4,1])
    ax_chisq = fig.add_subplot(gs[1,1])
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    for w in ws:
        for m in ms:
            if not allowed_combintation(m,w):
                continue
            for s in ss:
                for e in expression:
                    if e == "haploid":
                        continue                        
                    ax_chisq.plot(xi_E[w][m][s][e], chisq_nu[w][m][s][e],
                              color=expression_colors[e],
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s])


    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$W=6$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='s', label=r"$W=7$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='D', label=r"$W=8$", linestyle='None', markersize=6, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,1), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=1$", linestyle='None', markersize=3, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=2$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=3$", linestyle='None', markersize=9, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,0.8), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color=expression_colors["dominant"], marker='o', linestyle='None', markersize=6, label="Dominant"),
        mlines.Line2D([], [], color=expression_colors["multiplicative-recessive"], marker='o', linestyle='None', markersize=6, label="Mult. Rec."),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,0.6), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="none", label=r"$s=1.1$"),
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="full", label=r"$s=2$"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,0.47), handletextpad=0.4))
    ax_chisq.tick_params(labelright=True, labelleft=False)
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_xlim(-0.4,0.5)
    ax_chisq.yaxis.set_label_position("right")
    save(fig, "fig_diploid_no_recombination_large_mw")

def fig_diploid_peak_discrepancies():
    ws = [6,7,8]
    ms = [1,2,3]
    ss = ["1.1", "2"]
    s_lw = {"1.1": 1, "2": 2}
    expression = ["dominant", "multiplicative-recessive", "haploid"]
    def allowed_combintation(m, w):
        if m==3 and w ==8:
            return False
        return True
    expression_colors = {"dominant": "blue", "multiplicative-recessive": "green", "haploid": "black"}
    expression_ls = {"dominant": "-", "multiplicative-recessive": "-", "haploid": "--"}
    experiments = {}
    suite = experiments_loader.Suite.load("sec-IV-B")
    for w in ws:
        experiments[w] = {}
        for m in ms:
            experiments[w][m] = {}
            if not allowed_combintation(m,w):
                continue
            for s in ss:
                experiments[w][m][s] = {}
                for e in expression:
                    name = f"IV-B - {s} - {e} - W{w} - m{m}"
                    experiments[w][m][s][e] = suite.with_name(name).experiment
    
    max_generations = experiments[8][2]["1.1"]["dominant"].max_generations

    boundary = {"1.1": 1e6, "2": 3e5}

    fig = plt.figure(layout="constrained", figsize=[4, 4], dpi=200)
    gs = gridspec.GridSpec(1,1,figure=fig,wspace=0,hspace=0)
    ax = fig.add_subplot(gs[0,0])
    for w in ws:
        for m in ms:
            if not allowed_combintation(m,w):
                continue
            hiss.pln("{{bold}}--- W%d m%d ---{{/}}", w, m)
            for s in ss:
                for e in ["dominant", "multiplicative-recessive"]:
                    exp = experiments[w][m][s][e]
                    hap = experiments[w][m][s]["haploid"]

                    cutoff = boundary[s]
                    exp_gen = exp.winning_generation_with_max[exp.winning_generation_with_max > 0]
                    fast_mean_exp = np.mean(exp_gen[exp_gen < cutoff])
                    fast_B = np.sum(exp_gen < cutoff)
                    slow_mean_exp = np.mean(exp_gen[(exp_gen >= cutoff) & (exp_gen < max_generations)])
                    slow_B = np.sum((exp_gen >= cutoff) & (exp_gen < max_generations))
                    exp_B = fast_B + slow_B
                    mean_exp = np.mean(exp_gen[exp_gen < max_generations])
                    
                    hap_gen = hap.winning_generation_with_max[hap.winning_generation_with_max > 0]
                    fast_mean_hap = np.mean(hap_gen[hap_gen < cutoff])
                    slow_mean_hap = np.mean(hap_gen[(hap_gen >= cutoff) & (hap_gen < max_generations)])
                    mean_hap = np.mean(hap_gen[hap_gen < max_generations])

                    fast_xi = (fast_mean_hap - fast_mean_exp) / fast_mean_exp
                    slow_xi = (slow_mean_hap - slow_mean_exp) / slow_mean_exp
                    xi = (mean_hap - mean_exp) / mean_exp
                    
                    ax.plot(fast_B, fast_xi, color="blue",
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s],
                              ls="--")
                    ax.plot(slow_B, slow_xi, color="red",
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s])

    ax.set_xscale("log")
    ax.axhline(0, ls=":", lw=1, color="black")
    ax.set_xlabel("$B$ in Peak")
    ax.set_ylabel(r"$\xi(E)$")    
    ax.add_artist(ax.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$W=6$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='s', label=r"$W=7$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='D', label=r"$W=8$", linestyle='None', markersize=6, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.7,1), handletextpad=0.4))
    ax.add_artist(ax.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=1$", linestyle='None', markersize=3, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=2$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=3$", linestyle='None', markersize=9, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.7,0.8), handletextpad=0.4))
    ax.add_artist(ax.legend(handles=[
        mlines.Line2D([], [], color="blue", marker='o', linestyle='None', markersize=6, label="Fast Peak"),
        mlines.Line2D([], [], color="red", marker='o', linestyle='None', markersize=6, label="Slow Peak"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.35,1), handletextpad=0.4))
    ax.add_artist(ax.legend(handles=[
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="none", label=r"$s=1.1$"),
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="full", label=r"$s=2$"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.35,0.85), handletextpad=0.4))
                                                                     
    save(fig, "fig_diploid_peak_discrepancies")


def fig_diploid_recombination_large_mw():
    ws = [6,7,8]
    ms = [1,2,3]
    ss = ["1.1", "2"]
    s_lw = {"1.1": 1, "2": 2}
    expression = ["dominant"]
    def allowed_combintation(m, w):
        if m==2 and w == 8:
            return False
        if m==3 and w == 7:
            return False
        if m==3 and w == 8:
            return False
        return True
    experiments_no_recombination = {}
    experiments_recombination = {}
    suite_no_recombination = experiments_loader.Suite.load("sec-IV-B")
    suite_recombination = experiments_loader.Suite.load("sec-IV-C")
    for w in ws:
        experiments_no_recombination[w] = {}
        experiments_recombination[w] = {}
        for m in ms:
            experiments_no_recombination[w][m] = {}
            experiments_recombination[w][m] = {}
            if not allowed_combintation(m,w):
                continue
            for s in ss:
                experiments_no_recombination[w][m][s] = {}
                experiments_recombination[w][m][s] = {}
                for e in expression:
                    name = f"IV-B - {s} - {e} - W{w} - m{m}"
                    experiments_no_recombination[w][m][s][e] = suite_no_recombination.with_name(name).experiment
                    name = f"IV-C - {s} - {e} - none - W{w} - m{m}"
                    experiments_recombination[w][m][s][e] = suite_recombination.with_name(name).experiment
                    num_nr = experiments_no_recombination[w][m][s][e].num_populations
                    num_r = experiments_recombination[w][m][s][e].num_populations
                    if num_nr < num_r:
                        print("Shrinking recombination experiment from", num_r, "to", num_nr)
                        experiments_recombination[w][m][s][e].winning_generation = experiments_recombination[w][m][s][e].winning_generation[:num_nr]
                        experiments_recombination[w][m][s][e].num_populations = num_nr
                    elif num_nr > num_r:
                        print("Shrinking no-recombination experiment from", num_nr, "to", num_r)
                        experiments_no_recombination[w][m][s][e].winning_generation = experiments_no_recombination[w][m][s][e].winning_generation[:num_r]
                        experiments_no_recombination[w][m][s][e].num_populations = num_r

    
    max_generations = experiments_no_recombination[6][1]["2"]["dominant"].max_generations

    fig = plt.figure(layout="tight", figsize=[(4+1)*3, 4*3], dpi=200)
    gs = gridspec.GridSpec(3,6,figure=fig,wspace=0,hspace=0, width_ratios=[4,1,4,1,4,1])
    share_ax_dist = None
    share_ax_delta = None
    xi_E = {}
    chisq_nu = {}
    for w in ws:
        i = ws.index(w)
        xi_E[w] = {}
        chisq_nu[w] = {}
        for m in ms:
            j = ms.index(m)
            xi_E[w][m] = {}
            chisq_nu[w][m] = {}
            if not allowed_combintation(m,w):
                continue

            ax_dist = fig.add_subplot(gs[i,2*j], sharex=share_ax_dist, sharey=share_ax_dist)
            if share_ax_dist == None:
                share_ax_dist = ax_dist
            ax_delta = fig.add_subplot(gs[i,2*j+1], sharey=ax_dist, sharex=share_ax_delta)
            if share_ax_delta == None:
                share_ax_delta = ax_delta
            if j == 0:
                ax_dist.set_ylabel("$F_{T_m}$")
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 1:
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=False)
            elif j == 2:
                ax_delta.set_ylabel("$F_{T_m}$")
                ax_delta.yaxis.set_label_position("right")
                ax_dist.tick_params(labelleft=False, labelright=False)
                ax_delta.tick_params(labelleft=False, labelright=True)
            if i == 0:
                ax_dist.set_xlabel("$T_m$ (Generations)")
                ax_delta.set_xlabel(r"$\xi$")
                ax_dist.xaxis.set_label_position("top")
                ax_delta.xaxis.set_label_position("top")
                ax_dist.tick_params(labelbottom=False, labeltop=True)
                ax_delta.tick_params(labelbottom=False, labeltop=True)
            elif i == 1:
                ax_dist.tick_params(labelbottom=False, labeltop=False)
                ax_delta.tick_params(labelbottom=False, labeltop=False)
            elif i == 2:
                ax_dist.set_xlabel("$T_m$ (Generations)")
                ax_delta.set_xlabel(r"$\xi$")

            ax_dist.text(0.05, 0.97, f"$W={w}; m={m}; B=({experiments_no_recombination[w][m]["1.1"]["dominant"].num_populations}, {experiments_no_recombination[w][m]["2"]["dominant"].num_populations})$", ha="left", va="top", transform=ax_dist.transAxes, fontsize=12)
            for s in ss:
                xi_E[w][m][s] = {}
                chisq_nu[w][m][s] = {}
                for e in expression:
                    exp_nr = experiments_no_recombination[w][m][s][e]
                    exp_r = experiments_recombination[w][m][s][e]
                    ax_dist.plot(exp_nr.cumulative_x, exp_nr.cumulative_winning_generation, lw=s_lw[s], color="blue")
                    ax_dist.plot(exp_r.cumulative_x, exp_r.cumulative_winning_generation, lw=s_lw[s], color="green")
                    d, quartiles = delta_sim_sim(exp_r, exp_nr)
                    ax_delta.plot(d, quartiles, lw=s_lw[s], color="black")
                    chisq_nu[w][m][s][e], xi_E[w][m][s][e] = chisq_xiE_sim_sim(exp_r, exp_nr)
                    print(f"W={w} m={m} s={s} xi={xi_E[w][m][s][e]:.3f} chi2nu={chisq_nu[w][m][s][e]:.3f}")
        
            ax_dist.set_xlim(2e1, 2e8)
            ax_dist.set_xscale("log")
            ax_dist.set_ylim(-0.05, 1.15)
            ax_delta.set_xlim(-0.3,0.3)
            ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
            ax_delta.axvline(0, ls=":", lw=1, color="black")
            ax_dist.axvline(max_generations, lw=1, color='#555', ls=':')

            if i == 1 and j == 1:
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color='blue', lw=1, label="Dominant; no recombination"),
                    mlines.Line2D([], [], color='green', lw=1, label="Dominant; with recombination"),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0,0.92), frameon=False))
            if i == 0 and j == 1:
                ax_dist.add_artist(ax_dist.legend(handles=[
                    mlines.Line2D([], [], color="black",  label=r"$s=1.1$", ls="-", lw=s_lw["1.1"]),
                    mlines.Line2D([], [], color="black",  label=r"$s=2$", ls="-", lw=s_lw["2"]),
                ], loc="upper left", fontsize=10, bbox_to_anchor=(0,0.92), frameon=False))

    gs_sub = gridspec.GridSpecFromSubplotSpec(2,2,subplot_spec=gs[2,2:4], hspace=0, wspace=0, width_ratios=[0.02,1], height_ratios=[0.02*5/4,1])
    ax_chisq = fig.add_subplot(gs_sub[1,1])
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    for w in ws:
        for m in ms:
            if not allowed_combintation(m,w):
                continue
            for s in ss:
                for e in expression:
                    if e == "haploid":
                        continue                        
                    ax_chisq.plot(xi_E[w][m][s][e], chisq_nu[w][m][s][e],
                              color="black",
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s])


    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$W=6$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='s', label=r"$W=7$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='D', label=r"$W=8$", linestyle='None', markersize=6, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,1), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=1$", linestyle='None', markersize=3, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=2$", linestyle='None', markersize=6, fillstyle="full"),
        mlines.Line2D([], [], color='black', marker='o', label=r"$m=3$", linestyle='None', markersize=9, fillstyle="full"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,0.8), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="none", label=r"$s=1.1$"),
        mlines.Line2D([], [], color="black", marker='o', linestyle='None', markersize=6, fillstyle="full", label=r"$s=2$"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0,0.6), handletextpad=0.4))
    ax_chisq.tick_params(labelright=True, labelleft=False)
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_xlim(-0.4,0.5)
    ax_chisq.yaxis.set_label_position("right")

    boundary = {"1.1": 1e6, "2": 3e5}

    gs_sub = gridspec.GridSpecFromSubplotSpec(2,2,subplot_spec=gs[1,4:6], hspace=0, wspace=0, width_ratios=[0.02,1], height_ratios=[0.02*5/4,1])
    ax_peaks = fig.add_subplot(gs_sub[1,1])
    gs_sub = gridspec.GridSpecFromSubplotSpec(2,2,subplot_spec=gs[2,4:6], hspace=0, wspace=0, width_ratios=[0.02,1], height_ratios=[0.02*5/4,1])
    for w in ws:
        for m in ms:
            if not allowed_combintation(m,w):
                continue
            hiss.pln("{{bold}}--- W%d m%d ---{{/}}", w, m)
            for s in ss:
                for e in ["dominant"]:
                    exp_r = experiments_recombination[w][m][s][e]
                    exp_nr = experiments_no_recombination[w][m][s][e]

                    cutoff = boundary[s]
                    exp_gen = exp_r.winning_generation_with_max[exp_r.winning_generation_with_max > 0]
                    fast_mean_exp = np.mean(exp_gen[exp_gen < cutoff])
                    fast_B = np.sum(exp_gen < cutoff)
                    slow_mean_exp = np.mean(exp_gen[(exp_gen >= cutoff) & (exp_gen < max_generations)])
                    slow_B = np.sum((exp_gen >= cutoff) & (exp_gen < max_generations))
                    exp_B = fast_B + slow_B
                    mean_exp = np.mean(exp_gen[exp_gen < max_generations])
                    
                    hap_gen = exp_nr.winning_generation_with_max[exp_nr.winning_generation_with_max > 0]
                    fast_mean_hap = np.mean(hap_gen[hap_gen < cutoff])
                    slow_mean_hap = np.mean(hap_gen[(hap_gen >= cutoff) & (hap_gen < max_generations)])
                    mean_hap = np.mean(hap_gen[hap_gen < max_generations])

                    fast_xi = (fast_mean_hap - fast_mean_exp) / fast_mean_exp
                    slow_xi = (slow_mean_hap - slow_mean_exp) / slow_mean_exp
                    xi = (mean_hap - mean_exp) / mean_exp
                    
                    ax_peaks.plot(fast_B, fast_xi, color="blue",
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s],
                              ls="--")
                    ax_peaks.plot(slow_B, slow_xi, color="red",
                              marker={6: "o", 7:"s", 8:"D"}[w], 
                              markersize = { 1: 3, 2: 6, 3: 9}[m],
                              fillstyle= {"1.1": "none", "2": "full"}[s])

    ax_peaks.set_xscale("log")
    ax_peaks.axhline(0, ls=":", lw=1, color="black")
    ax_peaks.set_xlabel("$B$ in Peak")
    ax_peaks.set_ylabel(r"$\xi(E)$")    
    ax_peaks.tick_params(labelright=True, labelleft=False)
    ax_peaks.yaxis.set_label_position("right")
   
    ax_peaks.add_artist(ax_peaks.legend(handles=[
        mlines.Line2D([], [], color="blue", marker='o', linestyle='None', markersize=6, label="Fast Peak"),
        mlines.Line2D([], [], color="red", marker='o', linestyle='None', markersize=6, label="Slow Peak"),
    ], loc="upper left", fontsize=10, frameon=False, bbox_to_anchor=(0.7,1), handletextpad=0.4))
                                                                     
    save(fig, "fig_diploid_recombination_large_mw")

def fig_validate_delta_m1():
    fig = plt.figure(layout="tight", figsize=[4+1+0.1+4, 4], dpi=200)
    gs = gridspec.GridSpec(1,4,figure=fig,wspace=0,hspace=0, width_ratios=[4,1,0.1, 4])
    ax_dist = fig.add_subplot(gs[0,0])
    ax_delta = fig.add_subplot(gs[0,1], sharey=ax_dist)
    gs = gridspec.GridSpecFromSubplotSpec(2,1,subplot_spec=gs[0,3], hspace=0, wspace=0, height_ratios=[0.2,0.8])
    ax_runtime = fig.add_subplot(gs[0,0])
    ax_chisq = fig.add_subplot(gs[1,0])

    suite = experiments_loader.Suite.load("delta-evaluation")
    regimes = ["1e-4", "1e-2", "1e0"]
    modes = ["MS", "∆S", "∆"]
    experiments = {}
    for mode in modes:
        experiments[mode] = {}
        for regime in regimes:
            name = f"delta-evaluation - {regime} - {mode}"
            experiments[mode][regime] = suite.with_name(name).experiment
    
    mode_colors = {"MS": "black", "∆S": "blue", "∆": "red"}
    regime_ls = {"1e-4": ":", "1e-2": "--", "1e0": "-"}
    regime_markers = {"1e-4": "D", "1e-2": "s", "1e0": "o"}

    for mode in modes:
        for regime in regimes:
            ax_dist.plot(experiments[mode][regime].cumulative_x, experiments[mode][regime].cumulative_winning_generation, lw=1, color=mode_colors[mode], ls=regime_ls[regime])
            if mode != "MS":
                d, quartiles = delta_sim_sim(experiments["MS"][regime], experiments[mode][regime])
                ax_delta.plot(d, quartiles, lw=1, color=mode_colors[mode], ls=regime_ls[regime])


    ax_dist.add_artist(ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', label=r"Multinomial-Sampling", ls="-", lw=1),
        mlines.Line2D([], [], color='red', label=r"$\Delta$ - no correction", linestyle='-', lw=1),
        mlines.Line2D([], [], color='blue', label=r"$\Delta$ - corrected", linestyle='-', lw=1),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.91), handletextpad=0.4))
    ax_dist.add_artist(ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', label=r"$\Delta s = 1$", ls="-", lw=1),
        mlines.Line2D([], [], color='black', label=r"$\Delta s = 10^{-2}$", ls="--", lw=1),
        mlines.Line2D([], [], color='black', label=r"$\Delta s = 10^{-4}$", ls=":", lw=1),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.72), handletextpad=0.4))

    ax_dist.text(0.04, 0.96, "A", fontsize=14, ha="left", va="top", transform=ax_dist.transAxes, weight="bold")
    ax_dist.set_xscale("log")
    ax_dist.set_xlim(5e2, 2e8)
    ax_dist.set_ylim(-0.05, 1.05)
    ax_dist.set_xlabel("$T_m$ (Generations)")
    ax_dist.set_ylabel("$F_{T_m}$")

    ax_delta.set_xlim(-0.3,0.3)
    ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
    ax_delta.axvline(0, ls=":", lw=1, color="black")
    ax_delta.set_xlabel(r"$\xi$")
    ax_delta.tick_params(labelleft=False, labelright=False)

    for mode in modes:
        for regime in regimes:
            if mode != "MS":
                chisq, xiE = chisq_xiE_sim_sim(experiments["MS"][regime], experiments[mode][regime])
                ax_chisq.plot(xiE, chisq, marker=regime_markers[regime], color=mode_colors[mode], alpha=0.5, linestyle='None')
            if mode != "∆":
                ax_runtime.plot(experiments[mode][regime].lower_quantile_runtime, 0, marker=regime_markers[regime], color=mode_colors[mode], alpha=0.5, linestyle='None')

    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', label="$\Delta s = 1$", marker='o', markersize=6, linestyle='None'),
        mlines.Line2D([], [], color='black', label="$\Delta s = 10^{-2}$", marker='s', markersize=6, linestyle='None'),
        mlines.Line2D([], [], color='black', label="$\Delta s = 10^{-4}$", marker='D', markersize=6, linestyle='None'),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.3), handletextpad=0.4))

    ax_chisq.text(0.01, 0.98, "C", fontsize=14, ha="left", va="top", transform=ax_chisq.transAxes, weight="bold")
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_yscale("log")
    ax_chisq.set_ylim(0.7,5e3)
    ax_chisq.tick_params(labelleft=False, labelright=True)
    ax_chisq.yaxis.set_label_position("right")

    ax_runtime.text(0.01, 0.88, "B", fontsize=14, ha="left", va="top", transform=ax_runtime.transAxes, weight="bold")
    ax_runtime.tick_params(labelleft=False, labelright=True, labelbottom=False, labeltop=True)
    ax_runtime.xaxis.set_label_position("top")
    ax_runtime.set_xlabel("Runtime (s/generation)")
    ax_runtime.set_yticks([])
    ax_runtime.set_xscale("log")
    ax_runtime.set_xlim(5e-8, 1.5e-5)

    save(fig, "fig_validate_delta_m1")

def fig_validate_delta_m3():
    fig = plt.figure(layout="tight", figsize=[4+1+0.1+4, 4], dpi=200)
    gs = gridspec.GridSpec(1,4,figure=fig,wspace=0,hspace=0, width_ratios=[4,1,0.1, 4])
    ax_dist = fig.add_subplot(gs[0,0])
    ax_delta = fig.add_subplot(gs[0,1], sharey=ax_dist)
    gs = gridspec.GridSpecFromSubplotSpec(2,1,subplot_spec=gs[0,3], hspace=0, wspace=0, height_ratios=[0.2,0.8])
    ax_runtime = fig.add_subplot(gs[0,0])
    ax_chisq = fig.add_subplot(gs[1,0])
    s_markersize = {"1.1": 6, "2.0": 4}
    s_lw = {"1.1": 1.5, "2.0": 1}

    G1OA = "ɣ1 - OA"
    G1OF = "ɣ1 - OF"
    G0OA = "ɣ0 - OA"
    G0OF = "ɣ0 - OF"
    GOs = [G1OF, G1OA, G0OF, G0OA]
    GOsLabel = {G1OA: r"$\gamma=1$; Arbitrary", G1OF: r"$\gamma=1$; Fixed", G0OA: r"$\gamma=0$; Arbitrary", G0OF: r"$\gamma=0$; Fixed"}
    GOls = {G1OA: "--",  G0OA: "-.", G1OF: "-", G0OF: ":"}
    GOfillstyle = {G0OF: "none", G0OA: "right", G1OA: "left", G1OF:"full"}

    suite = experiments_loader.Suite.load("delta-evaluation")
    experiments = {}
    for mode in ["MS", "∆", "∆S"]:
        experiments[mode] = {}
        for s in ["1.1", "2.0"]:
            experiments[mode][s] = {}
            for GO in GOs:
                name = f"delta-evaluation - {GO} - m3 - {s} - {mode}"
                experiments[mode][s][GO] = suite.with_name(name).experiment

    for s in ["1.1", "2.0"]:
        for GO in GOs:
            ax_dist.plot(experiments["MS"][s][GO].cumulative_x, experiments["MS"][s][GO].cumulative_winning_generation, lw=s_lw[s], color="black", ls=GOls[GO])
            ax_dist.plot(experiments["∆"][s][GO].cumulative_x, experiments["∆"][s][GO].cumulative_winning_generation, lw=s_lw[s], color="red", ls=GOls[GO])
            d, quartiles = delta_sim_sim(experiments["MS"][s][GO], experiments["∆"][s][GO])
            ax_delta.plot(d, quartiles, lw=1, color="red", ls=GOls[GO])
            chisq, xiE = chisq_xiE_sim_sim(experiments["MS"][s][GO], experiments["∆"][s][GO])
            ax_chisq.plot(xiE, chisq, marker='o', color="red", linestyle='None', fillstyle=GOfillstyle[GO], markersize=s_markersize[s])

            ax_dist.plot(experiments["∆S"][s][GO].cumulative_x, experiments["∆S"][s][GO].cumulative_winning_generation, lw=s_lw[s], color="blue", ls=GOls[GO])
            d, quartiles = delta_sim_sim(experiments["MS"][s][GO], experiments["∆S"][s][GO])
            ax_delta.plot(d, quartiles, lw=s_lw[s], color="blue", ls=GOls[GO])
            chisq, xiE = chisq_xiE_sim_sim(experiments["MS"][s][GO], experiments["∆S"][s][GO])
            ax_chisq.plot(xiE, chisq, marker='o', color="blue", linestyle='None', fillstyle=GOfillstyle[GO], markersize=s_markersize[s])

            if s == "1.1":
                ax_runtime.plot(experiments["MS"][s][GO].lower_quantile_runtime, 0, marker='o', color="black", linestyle='None', fillstyle=GOfillstyle[GO], markersize=s_markersize[s])
                ax_runtime.plot(experiments["∆S"][s][GO].lower_quantile_runtime, 0, marker='o', color="blue", linestyle='None', fillstyle=GOfillstyle[GO], markersize=s_markersize[s])


    ax_dist.add_artist(ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', label=r"Multinomial-Sampling", ls="-", lw=1),
        mlines.Line2D([], [], color='red', label=r"$\Delta$ - no correction", linestyle='-', lw=1),
        mlines.Line2D([], [], color='blue', label=r"$\Delta$ - corrected", linestyle='-', lw=1),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.91), handletextpad=0.4))
    ax_dist.add_artist(ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', label=GOsLabel[G1OF], ls=GOls[G1OF], lw=1),
        mlines.Line2D([], [], color='black', label=GOsLabel[G0OF], ls=GOls[G0OF], lw=1),
        mlines.Line2D([], [], color='black', label=GOsLabel[G1OA], ls=GOls[G1OA], lw=1),
        mlines.Line2D([], [], color='black', label=GOsLabel[G0OA], ls=GOls[G0OA], lw=1),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.7), handletextpad=0.4))
    ax_dist.add_artist(ax_dist.legend(handles=[
        mlines.Line2D([], [], color='black', label="$s=2$", ls="-", lw=s_lw["2.0"]),
        mlines.Line2D([], [], color='black', label="$s=1.1$", ls="-", lw=s_lw["1.1"]),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.4), handletextpad=0.4))

    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', label=GOsLabel[G1OF], marker='o', markersize=6, fillstyle=GOfillstyle[G1OF], linestyle='None'),
        mlines.Line2D([], [], color='black', label=GOsLabel[G0OF], marker='o', markersize=6, fillstyle=GOfillstyle[G0OF], linestyle='None'),
        mlines.Line2D([], [], color='black', label=GOsLabel[G1OA], marker='o', markersize=6, fillstyle=GOfillstyle[G1OA], linestyle='None'),
        mlines.Line2D([], [], color='black', label=GOsLabel[G0OA], marker='o', markersize=6, fillstyle=GOfillstyle[G0OA], linestyle='None'),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0,0.42), handletextpad=0.4))
    ax_chisq.add_artist(ax_chisq.legend(handles=[
        mlines.Line2D([], [], color='black', label="$s=2$", marker='o', markersize=s_markersize["2.0"], linestyle='None'),
        mlines.Line2D([], [], color='black', label="$s=1.1$", marker='o', markersize=s_markersize["1.1"], linestyle='None'),
    ],fontsize=8, loc="upper left", frameon=False, bbox_to_anchor=(0.37,0.25), handletextpad=0.4))
    

    ax_dist.text(0.04, 0.96, "A", fontsize=14, ha="left", va="top", transform=ax_dist.transAxes, weight="bold")
    ax_dist.set_xscale("log")
    ax_dist.set_xlim(2e3, 2e8)
    ax_dist.set_ylim(-0.05, 1.05)
    ax_dist.set_xlabel("$T_m$ (Generations)")
    ax_dist.set_ylabel("$F_{T_m}$")

    ax_delta.set_xlim(-0.3,0.3)
    ax_delta.set_xticks([-0.2,0,0.2], labels=["-0.2","0","0.2"])
    ax_delta.axvline(0, ls=":", lw=1, color="black")
    ax_delta.set_xlabel(r"$\xi$")
    ax_delta.tick_params(labelleft=False, labelright=False)

    ax_chisq.text(0.01, 0.98, "C", fontsize=14, ha="left", va="top", transform=ax_chisq.transAxes, weight="bold")
    ax_chisq.axhline(1, ls=":", lw=1, color="black")
    ax_chisq.axvline(0, ls=":", lw=1, color="black")
    ax_chisq.set_xlabel(r"$\xi(E)$")
    ax_chisq.set_ylabel(r"$\chi^2_\nu$")
    ax_chisq.set_yscale("log")
    ax_chisq.set_ylim(0.7, 900)
    ax_chisq.tick_params(labelleft=False, labelright=True)
    ax_chisq.yaxis.set_label_position("right")

    ax_runtime.text(0.01, 0.88, "B", fontsize=14, ha="left", va="top", transform=ax_runtime.transAxes, weight="bold")
    ax_runtime.tick_params(labelleft=False, labelright=True, labelbottom=False, labeltop=True)
    ax_runtime.xaxis.set_label_position("top")
    ax_runtime.set_xlabel("Runtime (s/generation)")
    ax_runtime.set_yticks([])
    ax_runtime.set_xscale("log")
    ax_runtime.set_xlim(5e-8, 1.5e-5)

    save(fig, "fig_validate_delta_m3")

if __name__ == "__main__":
    main()

