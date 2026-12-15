[**ClusterIDNV**](https://docs.vulkan.org/refpages/latest/refpages/source/ClusterIDNV.html) — Contains the triangle cluster ID of a hit triangle in cluster acceleration structure

## Description

`ClusterIDNV`

A variable decorated with the `ClusterIDNV` decoration will contain the triangle cluster ID of a hit triangle in a cluster acceleration structure if the current ray hit a triangle primitive or `-1` otherwise.

### Valid Usage

- The `ClusterIDNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `ClusterIDNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ClusterIDNV` **must** be declared as a scalar 32-bit integer value
