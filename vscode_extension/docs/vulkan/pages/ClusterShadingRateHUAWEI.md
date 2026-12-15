[**ClusterShadingRateHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/ClusterShadingRateHUAWEI.html) — cluster culling shader output variable

## Description

`ClusterShadingRateHUAWEI`

The `ClusterShadingRateHUAWEI` decoration can be used to decorate a cluster culling shader output variable. This variable will contain an integer value specifying the shading rate of a rendering cluster.

### Valid Usage

- The `ClusterShadingRateHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `ClusterShadingRateHUAWEI` **must** be declared as a scalar 32-bit integer value
