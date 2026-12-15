[**FirstIndexHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/FirstIndexHUAWEI.html) — cluster culling shader output variable

## Description

`FirstIndexHUAWEI`

The `FirstIndexHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this indexed mode specific variable will contain an integer value that specifies the base index within the index buffer corresponding to a cluster.

### Valid Usage

- The `FirstIndexHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `FirstIndexHUAWEI` **must** be declared as a scalar 32-bit integer value
