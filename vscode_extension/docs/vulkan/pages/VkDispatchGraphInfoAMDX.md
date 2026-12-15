[**VkDispatchGraphInfoAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphInfoAMDX.html) — Structure specifying node parameters for execution graph dispatch

The `VkDispatchGraphInfoAMDX` structure is defined as:

```c
// Provided by VK_AMDX_shader_enqueue
typedef struct VkDispatchGraphInfoAMDX {
    uint32_t nodeIndex;
    uint32_t payloadCount;
    VkDeviceOrHostAddressConstAMDX payloads;
    uint64_t payloadStride;
} VkDispatchGraphInfoAMDX;
```

## Members

- `nodeIndex` is the index of a node in an execution graph to be dispatched.
- `payloadCount` is the number of payloads to dispatch for the specified node.
- `payloads` is a device or host address pointer to a flat array of payloads with size equal to the product of `payloadCount` and `payloadStride`.
- `payloadStride` is the byte stride between successive payloads in `payloads`.

## Description

Whether `payloads` is consumed as a device or host pointer is defined by the command this structure is used in.

### Valid Usage

- `payloadCount` **must** be no greater than [`maxExecutionGraphShaderPayloadCount`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxExecutionGraphShaderPayloadCount)

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkDeviceOrHostAddressConstAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstAMDX.html), [VkDispatchGraphCountInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphCountInfoAMDX.html)
