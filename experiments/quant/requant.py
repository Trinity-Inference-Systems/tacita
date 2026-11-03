# /// script
# requires-python = ">=3.11"
# dependencies = ["onnxruntime==1.28.0", "onnx==1.23.2", "numpy"]
# ///
"""Re-quantize sherpa-onnx's fp32 Parakeet Unified English export with
ONNX Runtime dynamic quantization, per-channel, int8 weights, MatMul only
by default, and write it under the file names dictatr's loader expects.

usage: uv run --script experiments/quant/requant.py [--pointwise-matmul] FP32_DIR OUT_DIR [QInt8|QUInt8 [OPS]]

OPS is a comma-separated op type list (default MatMul; "MatMul,Conv" also
quantizes the convolutions, as the installed export does).

--pointwise-matmul first rewrites the encoder's 1-D pointwise convolutions
(kernel 1, one group: the two in each Conformer convolution module) as
Transpose, MatMul, Add, Transpose, so MatMul-only quantization covers their
weights too; the depthwise and subsampling convolutions stay fp32.

Also prints how an export was quantized (weight type and whether weight
scales are per-tensor or per-channel) with --inspect DIR.
"""
import argparse
import os
import shutil

import onnx
from onnx import helper, numpy_helper
from onnxruntime.quantization import QuantType, quantize_dynamic


def inspect(d):
    for part in ("encoder", "decoder", "joiner"):
        m = onnx.load(os.path.join(d, f"{part}.int8.onnx"), load_external_data=False)
        ops = {}
        for n in m.graph.node:
            ops[n.op_type] = ops.get(n.op_type, 0) + 1
        inits = {i.name: i for i in m.graph.initializer}
        scales = [i for n, i in inits.items() if n.endswith("_scale")]
        zps = [i for n, i in inits.items() if n.endswith("_zero_point")]
        per_channel = sum(1 for s in scales if len(s.dims) and s.dims[0] > 1)
        zp_types = {onnx.TensorProto.DataType.Name(z.data_type) for z in zps}
        quant_ops = {k: v for k, v in ops.items() if "Integer" in k or "Quant" in k or k in ("MatMul", "Conv")}
        print(f"{part}: ops {quant_ops}; weight scales {len(scales)} ({per_channel} per-channel); zero-point types {sorted(zp_types)}")


def pointwise_to_matmul(src, dst):
    """Write src with every kernel-1, group-1 Conv1d as MatMul to dst."""
    m = onnx.load(src)
    inits = {i.name: i for i in m.graph.initializer}
    uses = {}
    for n in m.graph.node:
        for i in n.input:
            uses[i] = uses.get(i, 0) + 1
    nodes, rewritten, dropped = [], 0, set()
    for n in m.graph.node:
        a = {x.name: helper.get_attribute_value(x) for x in n.attribute}
        w = inits.get(n.input[1]) if n.op_type == "Conv" and len(n.input) > 1 else None
        if (
            w is None
            or list(a.get("kernel_shape", [])) != [1]
            or a.get("group", 1) != 1
            or any(v != 0 for v in a.get("pads", [0, 0]))
            or any(v != 1 for v in a.get("strides", [1]) + a.get("dilations", [1]))
        ):
            nodes.append(n)
            continue
        cout, cin, _ = w.dims
        wt = numpy_helper.to_array(w).reshape(cout, cin).T.copy()  # [Cin, Cout]
        p = f"{n.name or n.output[0]}/pw"
        m.graph.initializer.append(numpy_helper.from_array(wt, f"{p}/weight"))
        nodes.append(helper.make_node("Transpose", [n.input[0]], [f"{p}/xt"], perm=[0, 2, 1]))
        nodes.append(helper.make_node("MatMul", [f"{p}/xt", f"{p}/weight"], [f"{p}/mm"], name=f"{p}/MatMul"))
        y = f"{p}/mm"
        if len(n.input) > 2 and n.input[2]:
            nodes.append(helper.make_node("Add", [y, n.input[2]], [f"{p}/add"]))
            y = f"{p}/add"
        nodes.append(helper.make_node("Transpose", [y], [n.output[0]], perm=[0, 2, 1]))
        uses[n.input[1]] -= 1
        if uses[n.input[1]] == 0:
            dropped.add(n.input[1])
        rewritten += 1
    del m.graph.node[:]
    m.graph.node.extend(nodes)
    keep = [i for i in m.graph.initializer if i.name not in dropped]
    del m.graph.initializer[:]
    m.graph.initializer.extend(keep)
    onnx.save(m, dst, save_as_external_data=True, all_tensors_to_one_file=True,
              location=os.path.basename(dst) + ".weights")
    print(f"rewrote {rewritten} pointwise convolutions as MatMul")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--inspect", metavar="DIR")
    ap.add_argument("--pointwise-matmul", action="store_true")
    ap.add_argument("src", nargs="?")
    ap.add_argument("dst", nargs="?")
    ap.add_argument("weight_type", nargs="?", default="QInt8", choices=["QInt8", "QUInt8"])
    ap.add_argument("ops", nargs="?", default="MatMul")
    args = ap.parse_args()
    if args.inspect:
        inspect(args.inspect)
        return
    os.makedirs(args.dst, exist_ok=True)
    for part in ("encoder", "decoder", "joiner"):
        out = os.path.join(args.dst, f"{part}.int8.onnx")
        if os.path.exists(out):
            continue
        model = os.path.join(args.src, f"{part}.onnx")
        tmp = os.path.join(args.dst, "tmp")
        if part == "encoder" and args.pointwise_matmul:
            os.makedirs(tmp, exist_ok=True)
            pointwise_to_matmul(model, os.path.join(tmp, "encoder.onnx"))
            model = os.path.join(tmp, "encoder.onnx")
        quantize_dynamic(
            model,
            out,
            op_types_to_quantize=args.ops.split(","),
            per_channel=True,
            weight_type=getattr(QuantType, args.weight_type),
        )
        shutil.rmtree(tmp, ignore_errors=True)
        print(part, os.path.getsize(out))
    shutil.copy(os.path.join(args.src, "tokens.txt"), os.path.join(args.dst, "tokens.txt"))
    inspect(args.dst)


if __name__ == "__main__":
    main()
