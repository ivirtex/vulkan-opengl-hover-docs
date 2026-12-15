[**FirstVertexHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/FirstVertexHUAWEI.html) — cluster culling shader output variable

## Description

`FirstVertexHUAWEI`

The `FirstVertexHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this non-indexed mode specific variable will contain an integer value that specifies the index of the first vertex in a cluster to draw.

### Valid Usage

- The `FirstVertexHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `FirstVertexHUAWEI` **must** be declared as a scalar 32-bit integer value
