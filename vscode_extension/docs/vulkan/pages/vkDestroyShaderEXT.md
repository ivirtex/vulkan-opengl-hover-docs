[**vkDestroyShaderEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyShaderEXT.html) — Destroy a shader object

To destroy a shader object, call:

```c
// Provided by VK_EXT_shader_object
void vkDestroyShaderEXT(
    VkDevice device,
    VkShaderEXT shader,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the shader object.
- `shader` is the handle of the shader object to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

## Description

Destroying a shader object used by one or more command buffers in the [recording or executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) causes those command buffers to move into the *invalid state*.

### Valid Usage

- The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature **must** be enabled
- All submitted commands that refer to `shader` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `shader` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `shader` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `shader` **must** be externally synchronized

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html)
