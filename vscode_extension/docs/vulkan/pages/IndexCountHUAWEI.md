[**IndexCountHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/IndexCountHUAWEI.html) — cluster culling shader output variable

## Description

`IndexCountHUAWEI`

The `IndexCountHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this indexed mode specific variable will contain an integer value that specifies the number of indexed vertices in a cluster to draw.

### Valid Usage

- The `IndexCountHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `IndexCountHUAWEI` **must** be declared as a scalar 32-bit integer value
