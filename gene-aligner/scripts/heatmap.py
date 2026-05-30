#!/usr/bin/env python3

import sys
import json
import argparse
import numpy as np
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
import seaborn as sns
from matplotlib.colors import LinearSegmentedColormap


def generate_heatmap(matrix_data, labels, output_path, title="Sequence Similarity Heatmap"):
    matrix = np.array(matrix_data, dtype=float)
    n = len(matrix)

    if not labels:
        labels = [f"Seq {i+1}" for i in range(n)]

    fig_width = max(8, n * 0.8 + 3)
    fig_height = max(7, n * 0.7 + 3)

    fig, ax = plt.subplots(figsize=(fig_width, fig_height))

    colors = ["#1a1a2e", "#16213e", "#0f3460", "#e94560", "#ff6b6b", "#2ecc71"]
    cmap = LinearSegmentedColormap.from_list("gene_align", colors, N=256)

    mask = np.zeros_like(matrix, dtype=bool)

    sns.heatmap(
        matrix,
        annot=True,
        fmt=".3f",
        cmap=cmap,
        mask=mask,
        square=True,
        linewidths=0.5,
        linecolor="#2c3e50",
        cbar_kws={
            "label": "Similarity Score",
            "shrink": 0.8,
        },
        xticklabels=labels,
        yticklabels=labels,
        ax=ax,
        vmin=0,
        vmax=1,
        annot_kws={"size": max(6, 12 - n // 5)},
    )

    ax.set_title(title, fontsize=14, fontweight="bold", color="#ecf0f1", pad=20)
    ax.set_xlabel("Sequences", fontsize=11, color="#bdc3c7", labelpad=10)
    ax.set_ylabel("Sequences", fontsize=11, color="#bdc3c7", labelpad=10)

    ax.tick_params(axis="both", which="both", labelsize=max(7, 10 - n // 8), colors="#ecf0f1")
    plt.setp(ax.get_xticklabels(), rotation=45, ha="right", rotation_mode="anchor")
    plt.setp(ax.get_yticklabels(), rotation=0)

    fig.patch.set_facecolor("#1a1a2e")
    ax.set_facecolor("#1a1a2e")

    cbar = ax.collections[0].colorbar
    cbar.ax.tick_params(colors="#ecf0f1")
    cbar.set_label("Similarity Score", color="#bdc3c7", fontsize=10)

    plt.tight_layout()

    fig.savefig(output_path, dpi=150, bbox_inches="tight", facecolor=fig.get_facecolor())
    plt.close(fig)


def main():
    parser = argparse.ArgumentParser(description="Generate similarity heatmap from JSON data")
    parser.add_argument("--input", required=True, help="Input JSON file path")
    parser.add_argument("--output", required=True, help="Output PNG file path")
    parser.add_argument("--title", default="Sequence Similarity Heatmap", help="Chart title")
    args = parser.parse_args()

    with open(args.input, "r") as f:
        data = json.load(f)

    matrix = data.get("matrix", [])
    labels = data.get("labels", [])

    if not matrix:
        print("Error: empty matrix data", file=sys.stderr)
        sys.exit(1)

    generate_heatmap(matrix, labels, args.output, args.title)
    print(f"Heatmap saved to {args.output}")


if __name__ == "__main__":
    main()
