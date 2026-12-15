[**VkTessellationDomainOrigin**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html) — Enum describing tessellation domain origin

The possible tessellation domain origins are specified by the [VkTessellationDomainOrigin](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html) enumeration:

```c
// Provided by VK_VERSION_1_1
typedef enum VkTessellationDomainOrigin {
    VK_TESSELLATION_DOMAIN_ORIGIN_UPPER_LEFT = 0,
    VK_TESSELLATION_DOMAIN_ORIGIN_LOWER_LEFT = 1,
  // Provided by VK_KHR_maintenance2
    VK_TESSELLATION_DOMAIN_ORIGIN_UPPER_LEFT_KHR = VK_TESSELLATION_DOMAIN_ORIGIN_UPPER_LEFT,
  // Provided by VK_KHR_maintenance2
    VK_TESSELLATION_DOMAIN_ORIGIN_LOWER_LEFT_KHR = VK_TESSELLATION_DOMAIN_ORIGIN_LOWER_LEFT,
} VkTessellationDomainOrigin;
```

```c
// Provided by VK_KHR_maintenance2
// Equivalent to VkTessellationDomainOrigin
typedef VkTessellationDomainOrigin VkTessellationDomainOriginKHR;
```

## Description

- [VK\_TESSELLATION\_DOMAIN\_ORIGIN\_UPPER\_LEFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html) specifies that the origin of the domain space is in the upper left corner, as shown in figure [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#img-tessellation-topology-ul](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#img-tessellation-topology-ul).
- [VK\_TESSELLATION\_DOMAIN\_ORIGIN\_LOWER\_LEFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOriginKHR.html) specifies that the origin of the domain space is in the lower left corner, as shown in figure [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#img-tessellation-topology-ll](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#img-tessellation-topology-ll).

This enum affects how the `VertexOrderCw` and `VertexOrderCcw` tessellation execution modes are interpreted, since the winding is defined relative to the orientation of the domain.

## See Also

[VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkPipelineTessellationDomainOriginStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationDomainOriginStateCreateInfo.html), [vkCmdSetTessellationDomainOriginEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetTessellationDomainOriginEXT.html)
