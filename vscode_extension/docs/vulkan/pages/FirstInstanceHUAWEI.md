[**FirstInstanceHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/FirstInstanceHUAWEI.html) — cluster culling shader output variable

## Description

`FirstInstanceHUAWEI`

The `FirstInstanceHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this variable will contain an integer value that specifies the instance ID of the first instance to draw.

### Valid Usage

- The `FirstInstanceHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `FirstInstanceHUAWEI` **must** be declared as a scalar 32-bit integer value
