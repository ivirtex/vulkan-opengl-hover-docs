[**InstanceCountHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/InstanceCountHUAWEI.html) — cluster culling shader output variable

## Description

`InstanceCountHUAWEI`

The `InstanceCountHUAWEI` decoration can be used to decorate a cluster culling shader output variable, this variable will contain an integer value that specifies the number of instances to draw in a cluster.

### Valid Usage

- The `InstanceCountHUAWEI` decoration **must** be used only within the `ClusterCullingHUAWEI` `Execution` `Model`
- The variable decorated with `InstanceCountHUAWEI` **must** be declared as a scalar 32-bit integer value
