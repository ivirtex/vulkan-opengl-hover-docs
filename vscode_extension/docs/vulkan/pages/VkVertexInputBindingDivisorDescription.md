[**VkVertexInputBindingDivisorDescription**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html) — Structure specifying a divisor used in instanced rendering

The individual divisor values per binding are specified using the `VkVertexInputBindingDivisorDescription` structure which is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkVertexInputBindingDivisorDescription {
    uint32_t binding;
    uint32_t divisor;
} VkVertexInputBindingDivisorDescription;
```

```c
// Provided by VK_KHR_vertex_attribute_divisor
// Equivalent to VkVertexInputBindingDivisorDescription
typedef VkVertexInputBindingDivisorDescription VkVertexInputBindingDivisorDescriptionKHR;
```

```c
// Provided by VK_EXT_vertex_attribute_divisor
// Equivalent to VkVertexInputBindingDivisorDescription
typedef VkVertexInputBindingDivisorDescription VkVertexInputBindingDivisorDescriptionEXT;
```

## Members

- `binding` is the binding number for which the divisor is specified.
- `divisor` is the number of successive instances that will use the same value of the vertex attribute when instanced rendering is enabled. For example, if the divisor is N, the same vertex attribute will be applied to N successive instances before moving on to the next vertex attribute. The maximum value of `divisor` is implementation-dependent and can be queried using [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`maxVertexAttribDivisor`. A value of `0` **can** be used for the divisor if the [`vertexAttributeInstanceRateZeroDivisor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vertexAttributeInstanceRateZeroDivisor) feature is enabled. In this case, the same vertex attribute will be applied to all instances.

## Description

If this structure is not used to define a divisor value for an attribute, then the divisor has a logical default value of 1.

### Valid Usage

- `binding` **must** be less than [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`maxVertexInputBindings`
- If the [`vertexAttributeInstanceRateZeroDivisor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vertexAttributeInstanceRateZeroDivisor) feature is not enabled, `divisor` **must** not be `0`
- If the [`vertexAttributeInstanceRateDivisor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vertexAttributeInstanceRateDivisor) feature is not enabled, `divisor` **must** be `1`
- `divisor` **must** be a value between `0` and [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)::`maxVertexAttribDivisor`, inclusive
- [VkVertexInputBindingDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html)::`inputRate` **must** be of type [VK\_VERTEX\_INPUT\_RATE\_INSTANCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html) for this `binding`

## See Also

[VK\_EXT\_vertex\_attribute\_divisor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_attribute_divisor.html), [VK\_KHR\_vertex\_attribute\_divisor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vertex_attribute_divisor.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html)
