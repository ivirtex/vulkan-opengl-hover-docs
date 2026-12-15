[**vkDestroyGpaSessionAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyGpaSessionAMD.html) — Destroy a GPA session object

To destroy a GPA session object, call:

```c
// Provided by VK_AMD_gpa_interface
void vkDestroyGpaSessionAMD(
    VkDevice device,
    VkGpaSessionAMD gpaSession,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the GPA session.
- `gpaSession` is the handle of the GPA session to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `gpaSession` **must** have completed execution

### Host Synchronization

- Host access to `gpaSession` **must** be externally synchronized

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
