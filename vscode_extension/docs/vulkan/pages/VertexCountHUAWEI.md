[**VertexCountHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/VertexCountHUAWEI.html) — cluster culling shader output variable

## Description

`VertexCountHUAWEI`

The `VertexCountHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this non-indexed mode specific variable will contain an integer value that specifies the number of vertices in a cluster to draw.

### Valid Usage

- The `VertexCountHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `VertexCountHUAWEI` **must** be declared as a scalar 32-bit integer value
